package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/teamswyg/riido-contracts/assignment"
)

type externalSessionReceipt struct {
	Digest string               `json:"digest"`
	Lease  externalSessionLease `json:"lease"`
}

func (s *DynamoDBAssignmentOperationStore) readExternalSessionReceipt(ctx context.Context, key map[string]map[string]string, digest string, credentials AWSCredentials) (externalSessionLease, bool, error) {
	item, found, err := s.getTaskAgentItem(ctx, key, credentials)
	if err != nil || !found {
		return externalSessionLease{}, false, err
	}
	var receipt externalSessionReceipt
	if err := json.Unmarshal([]byte(dynamoDBStringValue(item, "payload")), &receipt); err != nil || receipt.Digest == "" || receipt.Lease.LeaseID == "" {
		return externalSessionLease{}, false, errors.New("invalid external session receipt")
	}
	if receipt.Digest != digest {
		return externalSessionLease{}, false, errExternalSessionRequestConflict
	}
	return receipt.Lease, true, nil
}

func (s *DynamoDBAssignmentOperationStore) changeExternalSession(ctx context.Context, p AuthorizationResult, thread AIAgentTaskThreadRecord, req externalSessionRequest) (externalSessionLease, error) {
	if !s.enableExternalSessionFence {
		return externalSessionLease{}, assignmentDependencyFailure(errors.New("native session fence unavailable"))
	}
	if p.WorkspaceID == "" || p.PrincipalID == "" || thread.ThreadID == "" || thread.TaskID == "" || thread.AgentID == "" || thread.AssignmentID == "" || !req.valid() {
		return externalSessionLease{}, ErrAuthorizationForbidden
	}
	credentials, err := s.credentialsProvider.Credentials(ctx)
	if err != nil {
		return externalSessionLease{}, err
	}
	binding := externalSessionDigest(p.PrincipalID, p.WorkspaceID, thread.TaskID, thread.ThreadID)
	receiptKey := externalSessionDynamoKey("RECEIPT", externalSessionDigest(p.PrincipalID, p.WorkspaceID, req.IdempotencyKey))
	digest := externalSessionDigest(binding, string(req.Operation), req.LeaseID)
	if result, found, err := s.readExternalSessionReceipt(ctx, receiptKey, digest, credentials); found || err != nil {
		return result, err
	}
	projection, found, err := s.loadAssignmentProjection(ctx, thread.AssignmentID, credentials)
	if err != nil {
		return externalSessionLease{}, err
	}
	a := projection.Assignment
	if !found || a.ID != thread.AssignmentID || a.AgentID != thread.AgentID || a.WorkspaceID != p.WorkspaceID || a.TaskID != thread.TaskID {
		return externalSessionLease{}, ErrAuthorizationForbidden
	}
	nativeID := assignment.ResumeSessionIDForAssignment(a)
	if nativeID == "" || !nativeFollowupProvider(a.RuntimeProvider) {
		return externalSessionLease{}, errNativeSessionUnavailable
	}
	key := externalSessionOwnerKey(a.RuntimeProvider, nativeID)
	current, err := s.externalSessionOwner(ctx, key, credentials)
	if err != nil {
		return externalSessionLease{}, err
	}
	items := []dynamoDBTransactWriteItem{}
	if req.Operation == externalSessionLink {
		if a.CreatedBy != p.PrincipalID {
			return externalSessionLease{}, ErrAuthorizationForbidden
		}
		if !isTerminal(a.State) {
			return externalSessionLease{}, errExternalSessionBusy
		}
		if err := s.nativeSessionAvailable(ctx, current, credentials); err != nil {
			return externalSessionLease{}, err
		}
		// Also cover assignments created before the native ownership row existed:
		// recheck the execution generation in the same transaction as link.
		generation, active, err := s.loadTaskAgentDurableExecutions(ctx, a.TaskID, a.AgentID)
		if err != nil {
			return externalSessionLease{}, err
		}
		for _, other := range active {
			if assignment.ResumeSessionIDForAssignment(other.Assignment) == nativeID || other.Assignment.ResumeSessionID == nativeID {
				return externalSessionLease{}, errExternalSessionBusy
			}
		}
		condition := &dynamoDBTransactWriteConditionCheckAction{TableName: s.tableName, Key: taskAgentDynamoKey(a.TaskID, a.AgentID, taskAgentGenerationSK), ConditionExpression: "attribute_not_exists(pk)"}
		if generation != "" {
			condition.ConditionExpression = "generation = :generation"
			condition.ExpressionAttributeValues = map[string]map[string]string{":generation": {"S": generation}}
		}
		items = append(items, dynamoDBTransactWriteItem{ConditionCheck: condition})
	}
	now := s.now().UTC()
	next, err := current.transition(req, binding, now)
	if err != nil {
		return externalSessionLease{}, err
	}
	items = append(items, externalSessionOwnerPut(s.tableName, key, current, next))
	receipt, err := json.Marshal(externalSessionReceipt{Digest: digest, Lease: next.Lease})
	if err != nil {
		return externalSessionLease{}, err
	}
	receiptItem := externalSessionDynamoKey("RECEIPT", externalSessionDigest(p.PrincipalID, p.WorkspaceID, req.IdempotencyKey))
	receiptItem["payload"] = map[string]string{"S": string(receipt)}
	receiptItem[assignmentContextTTLAttribute] = map[string]string{"N": strconv.FormatInt(now.Add(7*24*time.Hour).Unix(), 10)}
	items = append(items, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: receiptItem, ConditionExpression: "attribute_not_exists(pk)"}})
	payload, err := json.Marshal(struct{ TransactItems []dynamoDBTransactWriteItem }{items})
	if err != nil {
		return externalSessionLease{}, err
	}
	_, err = doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBTransactWriteTarget, payload: payload, credentials: credentials, httpClient: s.httpClient, now: s.now})
	if err == nil {
		return next.Lease, nil
	}
	// A lost response may follow a committed transaction. Recover only the
	// original actor's exact request, without reviving or extending its lease.
	result, found, readErr := s.readExternalSessionReceipt(ctx, receiptKey, digest, credentials)
	if found || readErr != nil {
		return result, readErr
	}
	if isDynamoDBTransactionContention(err) {
		return externalSessionLease{}, errExternalSessionBusy
	}
	return externalSessionLease{}, err
}

type externalSessionWriter interface {
	changeExternalSession(context.Context, AuthorizationResult, AIAgentTaskThreadRecord, externalSessionRequest) (externalSessionLease, error)
}

func (s *Store) changeExternalSession(ctx context.Context, p AuthorizationResult, thread AIAgentTaskThreadRecord, req externalSessionRequest) (externalSessionLease, error) {
	writer, ok := s.operationStore.(externalSessionWriter)
	if !ok {
		return externalSessionLease{}, assignmentDependencyFailure(errors.New("external session store unavailable"))
	}
	return writer.changeExternalSession(ctx, p, thread, req)
}

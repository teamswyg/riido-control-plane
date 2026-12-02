package riidoaiserver

import (
	"context"
	"encoding/json"
	"strings"
)

const externalSummaryLimit = 16 << 10

type externalSessionPush struct {
	SessionWriteTarget
	Summary string `json:"summary"`
}

func (t externalSessionPush) valid() bool {
	return t.Action == "push" && len(t.Summary) <= externalSummaryLimit && strings.TrimSpace(t.Summary) != "" && t.ContentDigest == sha256Hex([]byte(t.Summary)) && (externalSessionRequest{externalSessionHeartbeat, t.IdempotencyKey, t.LeaseID}).valid()
}

func (j externalSessionJob) target() SessionWriteTarget {
	return SessionWriteTarget{WorkspaceID: j.WorkspaceID, TaskID: j.TaskID, ThreadID: j.ThreadID, Action: "push", IdempotencyKey: j.RequestKey, LeaseID: j.LeaseID, ContentDigest: sha256Hex([]byte(j.Summary))}
}

type externalPushStore interface {
	queueExternalSummary(context.Context, AuthorizationResult, AIAgentTaskThreadRecord, externalSessionPush) (externalJobStatus, error)
}

func (s *Store) queueExternalSummary(ctx context.Context, p AuthorizationResult, th AIAgentTaskThreadRecord, input externalSessionPush) (externalJobStatus, error) {
	ops, ok := s.operationStore.(externalPushStore)
	if !ok {
		return externalJobStatus{}, errSessionAuthorityUnavailable
	}
	return ops.queueExternalSummary(ctx, p, th, input)
}

func (s *DynamoDBAssignmentOperationStore) sessionTransaction(ctx context.Context, creds AWSCredentials, items ...dynamoDBTransactWriteItem) error {
	body, err := json.Marshal(struct{ TransactItems []dynamoDBTransactWriteItem }{items})
	if err != nil {
		return err
	}
	_, err = doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBTransactWriteTarget, payload: body, credentials: creds, httpClient: s.httpClient, now: s.now})
	return err
}

func externalQueueKey(id string) map[string]map[string]string {
	return map[string]map[string]string{"pk": {"S": "CLI_EXTERNAL_JOBS_PENDING"}, "sk": {"S": id}}
}

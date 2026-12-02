package riidoaiserver

import (
	"context"
	"errors"

	"github.com/teamswyg/riido-contracts/assignment"
)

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
		condition, err := s.externalLinkFence(ctx, credentials, p, current, a, nativeID)
		if err != nil {
			return externalSessionLease{}, err
		}
		items = append(items, condition)
	}
	now := s.now().UTC()
	next, err := current.transition(req, binding, now)
	if err != nil {
		return externalSessionLease{}, err
	}
	ownerPut, err := externalSessionOwnerPut(s.tableName, key, current, next)
	if err != nil {
		return externalSessionLease{}, err
	}
	items = append(items, ownerPut)
	return s.commitExternalLease(ctx, credentials, items, receiptKey, digest, next, now)
}

package riidoaiserver

import (
	"context"
	"strconv"
	"time"

	"github.com/teamswyg/riido-contracts/assignment"
)

func (s *DynamoDBAssignmentOperationStore) queueExternalSummary(ctx context.Context, p AuthorizationResult, th AIAgentTaskThreadRecord, input externalSessionPush) (externalJobStatus, error) {
	var empty externalJobStatus
	if !s.enableExternalSessionFence || !input.valid() || p.PrincipalID == "" || p.WorkspaceID != input.WorkspaceID || th.TaskID != input.TaskID || th.ThreadID != input.ThreadID {
		return empty, ErrAuthorizationForbidden
	}
	creds, err := s.credentialsProvider.Credentials(ctx)
	if err != nil {
		return empty, err
	}
	id := externalSessionJobID(p.PrincipalID, p.WorkspaceID, th.TaskID, th.ThreadID, input.IdempotencyKey)
	replay := func() (externalJobStatus, bool, error) {
		return s.replayExternalSummary(ctx, creds, id, p.PrincipalID, input.SessionWriteTarget)
	}
	if j, found, err := replay(); found || err != nil {
		return j, err
	}
	proj, found, err := s.loadAssignmentProjection(ctx, th.AssignmentID, creds)
	if err != nil {
		return empty, err
	}
	a := proj.Assignment
	if !found || a.ID != th.AssignmentID || a.TaskID != th.TaskID || a.WorkspaceID != p.WorkspaceID || a.AgentID != th.AgentID {
		return empty, ErrAuthorizationForbidden
	}
	native := assignment.ResumeSessionIDForAssignment(a)
	if native == "" {
		return empty, errNativeSessionUnavailable
	}
	ownerKey := externalSessionOwnerKey(a.RuntimeProvider, native)
	owner, err := s.externalSessionOwner(ctx, ownerKey, creds)
	if err != nil {
		return empty, err
	}
	now := s.now().UTC()
	binding := externalSessionDigest(p.PrincipalID, p.WorkspaceID, th.TaskID, th.ThreadID)
	next, err := owner.transition(externalSessionRequest{externalSessionHeartbeat, input.IdempotencyKey, input.LeaseID}, binding, now)
	if err != nil {
		return empty, err
	}
	j := externalSessionJob{ID: id, WorkspaceID: p.WorkspaceID, TaskID: th.TaskID, ThreadID: th.ThreadID, OwnerID: p.PrincipalID, LeaseID: input.LeaseID, Binding: binding, Summary: input.Summary, State: "queued", Revision: externalSessionNonce(), CreatedAt: now, ExpiresAt: now.Add(24 * time.Hour), RequestKey: input.IdempotencyKey, NativeOwnerKey: ownerKey["pk"]["S"], AssignmentID: a.ID}
	job, err := externalSessionJobPut(s.tableName, "", j)
	if err != nil {
		return empty, err
	}
	index := externalQueueKey(j.ID)
	index[assignmentContextTTLAttribute] = map[string]string{"N": strconv.FormatInt(now.Add(7*24*time.Hour).Unix(), 10)}
	ownerPut, err := externalSessionOwnerPut(s.tableName, ownerKey, owner, next)
	if err != nil {
		return empty, err
	}
	err = s.sessionTransaction(ctx, creds, job, ownerPut, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: index, ConditionExpression: "attribute_not_exists(pk)"}})
	if err == nil {
		return j.status(), nil
	}
	if prior, found, readErr := replay(); found || readErr != nil {
		return prior, readErr
	}
	if isDynamoDBTransactionContention(err) {
		return empty, errExternalSessionBusy
	}
	return empty, err
}

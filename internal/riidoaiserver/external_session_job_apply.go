package riidoaiserver

import (
	"context"
	"errors"
)

func (s *DynamoDBAssignmentOperationStore) applyExternalSummary(ctx context.Context, creds AWSCredentials, history AIAgentClientStore, authority externalJobAuthority, id string) error {
	job, ok, err := s.readExternalSessionJob(ctx, id, creds)
	if err != nil {
		return err
	}
	del := dynamoDBTransactWriteItem{Delete: &dynamoDBTransactWriteDeleteAction{TableName: s.tableName, Key: externalQueueKey(id)}}
	if !ok || job.State == "applied" || job.State == "failed" || job.State == "canceled" {
		return s.sessionTransaction(ctx, creds, del)
	}
	finish := func(state, reason string, extra ...dynamoDBTransactWriteItem) error {
		old := job.Revision
		job.Revision = externalSessionNonce()
		job.State = state
		job.Reason = reason
		update, err := externalSessionJobPut(s.tableName, old, job)
		if err != nil {
			return err
		}
		return s.sessionTransaction(ctx, creds, append([]dynamoDBTransactWriteItem{update, del}, extra...)...)
	}
	if !s.now().Before(job.ExpiresAt) {
		return finish("failed", "expired")
	}
	// Check live task membership/installation and the CP-visible thread before
	// creating a message. Fail closed and retry transient authority outages.
	actor, err := authority.authorizeExternalJob(ctx, job)
	if errors.Is(err, ErrAuthorizationForbidden) || err == nil && actor != job.OwnerID {
		return finish("failed", "permission_revoked")
	}
	if err != nil {
		return err
	}
	p := AuthorizationResult{PrincipalID: actor, WorkspaceID: job.WorkspaceID}
	visible, err := history.ListAIAgentTaskThreadHistory(ctx, p, job.TaskID)
	if err != nil {
		return err
	}
	thread, err := selectAIAgentHistoryThreadForFollowup(visible, job.TaskID, job.ThreadID)
	if err != nil {
		return finish("failed", "target_deleted")
	}
	current, err := s.externalJobMatchesThread(ctx, creds, job, thread)
	if err != nil {
		return err
	}
	if !current {
		return finish("failed", "session_forked")
	}
	key := sessionDynamoItem{"pk": {"S": job.NativeOwnerKey}, "sk": {"S": "OWNER"}}
	owner, err := s.externalSessionOwner(ctx, key, creds)
	if err != nil {
		return err
	}
	if owner.NativeAssignmentID != "" {
		if err := s.nativeSessionAvailable(ctx, owner, creds); errors.Is(err, errExternalSessionBusy) {
			return nil
		} else if err != nil {
			return err
		}
	} else if owner.Binding != job.Binding || owner.Lease.LeaseID != job.LeaseID {
		return finish("failed", "session_forked")
	}
	return s.commitExternalMessage(ctx, creds, authority, &job, key, owner, finish)
}

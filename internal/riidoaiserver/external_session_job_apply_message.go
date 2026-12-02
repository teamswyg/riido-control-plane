package riidoaiserver

import (
	"context"
	"errors"
)

func (s *DynamoDBAssignmentOperationStore) commitExternalMessage(ctx context.Context, creds AWSCredentials, authority externalJobAuthority, job *externalSessionJob, key sessionDynamoItem, owner externalSessionOwner, finish func(string, string, ...dynamoDBTransactWriteItem) error) error {
	if job.State == "queued" {
		previous := job.Revision
		job.Revision = externalSessionNonce()
		job.State = "applying"
		put, err := externalSessionJobPut(s.tableName, previous, *job)
		if err != nil {
			return err
		}
		if err = s.sessionTransaction(ctx, creds, put); err != nil {
			return err
		}
	}
	actor, err := authority.authorizeExternalJob(ctx, *job)
	if errors.Is(err, ErrAuthorizationForbidden) || err == nil && actor != job.OwnerID {
		return finish("failed", "permission_revoked")
	}
	if err != nil {
		return err
	}
	now := s.now().UTC()
	if !now.Before(job.ExpiresAt) {
		return finish("failed", "expired")
	}
	job.ResultMessageID = "msg_" + externalSessionDigest(job.ID)
	put, err := s.externalMessagePut(*job, now)
	if err != nil {
		return err
	}
	fence := dynamoDBTransactWriteItem{ConditionCheck: &dynamoDBTransactWriteConditionCheckAction{TableName: s.tableName, Key: key, ConditionExpression: "revision = :revision", ExpressionAttributeValues: sessionDynamoItem{":revision": {"S": owner.Revision}}}}
	return finish("applied", "", put, fence)
}

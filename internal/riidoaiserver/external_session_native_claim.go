package riidoaiserver

import (
	"context"
	"encoding/json"
)

// Replacing a native owner requires proof its assignment is terminal. A missing
// projection or unknown state protects the session the same way as a running one.
func (s *DynamoDBAssignmentOperationStore) nativeSessionAvailable(ctx context.Context, owner externalSessionOwner, credentials AWSCredentials) error {
	if owner.Lease.State == "active" {
		return errExternalSessionBusy
	}
	if owner.NativeAssignmentID == "" {
		return nil
	}
	projection, exists, err := s.loadAssignmentProjection(ctx, owner.NativeAssignmentID, credentials)
	if err != nil {
		return err
	}
	if !exists || projection.Assignment.ID != owner.NativeAssignmentID || !isTerminal(projection.Assignment.State) {
		return errExternalSessionBusy
	}
	return nil
}

func externalSessionOwnerPut(table string, key map[string]map[string]string, previous, next externalSessionOwner) (dynamoDBTransactWriteItem, error) {
	raw, err := json.Marshal(next)
	if err != nil {
		return dynamoDBTransactWriteItem{}, err
	}
	item := map[string]map[string]string{"pk": key["pk"], "sk": key["sk"], "revision": {"S": next.Revision}, "payload": {"S": string(raw)}}
	put := &dynamoDBTransactWritePutAction{TableName: table, Item: item, ConditionExpression: "attribute_not_exists(pk)"}
	if previous.Revision != "" {
		put.ConditionExpression = "revision = :expected"
		put.ExpressionAttributeValues = map[string]map[string]string{":expected": {"S": previous.Revision}}
	}
	return dynamoDBTransactWriteItem{Put: put}, nil
}

// The claim belongs in the same transaction as creation of the runnable
// assignment. A preflight in the thread handler alone races external link.
func (s *DynamoDBAssignmentOperationStore) nativeSessionCreationClaim(ctx context.Context, a Assignment, credentials AWSCredentials) (dynamoDBTransactWriteItem, error) {
	key := externalSessionOwnerKey(a.RuntimeProvider, a.ResumeSessionID)
	owner, err := s.externalSessionOwner(ctx, key, credentials)
	if err != nil {
		return dynamoDBTransactWriteItem{}, err
	}
	if owner.NativeAssignmentID != a.ID {
		if err := s.nativeSessionAvailable(ctx, owner, credentials); err != nil {
			return dynamoDBTransactWriteItem{}, err
		}
	}
	return externalSessionOwnerPut(s.tableName, key, owner, externalSessionOwner{Revision: externalSessionNonce(), NativeAssignmentID: a.ID})
}

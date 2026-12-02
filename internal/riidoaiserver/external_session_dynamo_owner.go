package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
)

func externalSessionDynamoKey(kind, digest string) map[string]map[string]string {
	return map[string]map[string]string{"pk": {"S": "CLI_EXTERNAL_SESSION#" + digest}, "sk": {"S": kind}}
}

// Provider IDs can identify the same retained session across Agent profiles.
// Never expose the raw provider session identifier in keys or error responses.
func externalSessionOwnerKey(provider, nativeID string) map[string]map[string]string {
	return externalSessionDynamoKey("OWNER", externalSessionDigest(provider, nativeID))
}

func (s *DynamoDBAssignmentOperationStore) externalSessionOwner(ctx context.Context, key map[string]map[string]string, credentials AWSCredentials) (externalSessionOwner, error) {
	item, exists, err := s.getTaskAgentItem(ctx, key, credentials)
	if err != nil || !exists {
		return externalSessionOwner{}, err
	}
	var owner externalSessionOwner
	if json.Unmarshal([]byte(dynamoDBStringValue(item, "payload")), &owner) != nil || owner.Revision == "" || owner.Revision != dynamoDBStringValue(item, "revision") || !owner.valid() {
		return externalSessionOwner{}, errors.New("invalid native session ownership record")
	}
	return owner, nil
}

func (o externalSessionOwner) valid() bool {
	if o.NativeAssignmentID != "" {
		return o.Binding == "" && o.Lease.State == ""
	}
	return o.Binding != "" && o.Lease.LeaseID != "" && !o.Lease.ExpiresAt.IsZero() && (o.Lease.State == "active" || o.Lease.State == "released")
}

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

func externalSessionOwnerPut(table string, key map[string]map[string]string, previous, next externalSessionOwner) dynamoDBTransactWriteItem {
	raw, _ := json.Marshal(next)
	item := map[string]map[string]string{"pk": key["pk"], "sk": key["sk"], "revision": {"S": next.Revision}, "payload": {"S": string(raw)}}
	put := &dynamoDBTransactWritePutAction{TableName: table, Item: item, ConditionExpression: "attribute_not_exists(pk)"}
	if previous.Revision != "" {
		put.ConditionExpression = "revision = :expected"
		put.ExpressionAttributeValues = map[string]map[string]string{":expected": {"S": previous.Revision}}
	}
	return dynamoDBTransactWriteItem{Put: put}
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
	return externalSessionOwnerPut(s.tableName, key, owner, externalSessionOwner{Revision: externalSessionNonce(), NativeAssignmentID: a.ID}), nil
}

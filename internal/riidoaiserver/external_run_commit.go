package riidoaiserver

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/teamswyg/riido-contracts/assignment"
)

type runReceipt struct {
	Digest   string `json:"digest"`
	ObjectID string `json:"object_id"`
}

func (rows runRows) leaseCheck(ctx context.Context, q runRequest) (dynamoDBTransactWriteItem, error) {
	var none dynamoDBTransactWriteItem
	t := rows.thread
	s := rows.store
	proj, found, err := s.loadAssignmentProjection(ctx, t.AssignmentID, rows.creds)
	if err != nil {
		return none, err
	}
	a := proj.Assignment
	if !found || a.ID != t.AssignmentID || a.WorkspaceID != q.WorkspaceID || a.TaskID != t.TaskID || a.AgentID != t.AgentID {
		return none, ErrAuthorizationForbidden
	}
	native := assignment.ResumeSessionIDForAssignment(a)
	if native == "" {
		return none, errExternalSessionLost
	}
	key := externalSessionOwnerKey(a.RuntimeProvider, native)
	owner, err := s.externalSessionOwner(ctx, key, rows.creds)
	if err != nil {
		return none, err
	}
	if owner.Binding != rows.binding || owner.Lease.State != "active" || owner.Lease.LeaseID != q.LeaseID || !s.now().Before(owner.Lease.ExpiresAt) {
		return none, errExternalSessionLost
	}
	return dynamoDBTransactWriteItem{ConditionCheck: &dynamoDBTransactWriteConditionCheckAction{TableName: s.tableName, Key: key, ConditionExpression: "revision = :r", ExpressionAttributeValues: sessionDynamoItem{":r": {"S": owner.Revision}}}}, nil
}

func (rows runRows) commit(ctx context.Context, q runRequest, steps bool, revision string, after runRecord, id string, lease dynamoDBTransactWriteItem) error {
	s := rows.store
	after.Revision = externalSessionNonce()
	payload, err := json.Marshal(after)
	if err != nil {
		return err
	}
	item := rows.recordKey(steps)
	item["payload"] = map[string]string{"S": string(payload)}
	item["revision"] = map[string]string{"S": after.Revision}
	put := &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: item, ConditionExpression: "attribute_not_exists(pk)"}
	if revision != "" {
		put.ConditionExpression = "revision = :r"
		put.ExpressionAttributeValues = sessionDynamoItem{":r": {"S": revision}}
	}
	data, err := json.Marshal(runReceipt{q.digest(), id})
	if err != nil {
		return err
	}
	receipt := rows.receiptKey(q)
	receipt["payload"] = map[string]string{"S": string(data)}
	receipt[assignmentContextTTLAttribute] = map[string]string{"N": strconv.FormatInt(s.now().Add(7*24*time.Hour).Unix(), 10)}
	return s.sessionTransaction(ctx, rows.creds, lease, dynamoDBTransactWriteItem{Put: put}, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: receipt, ConditionExpression: "attribute_not_exists(pk)"}})
}

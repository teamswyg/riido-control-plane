package riidoaiserver

import (
	"context"
	"encoding/json"
	"strconv"
)

func (s *DynamoDBAssignmentOperationStore) SaveToolApproval(ctx context.Context, record storedToolApproval, expected *storedToolApproval, projection AssignmentProjection) error {
	payload, err := json.Marshal(record)
	if err != nil {
		return err
	}
	r := record.Request
	item := toolApprovalDynamoKey(r.TaskID, r.AssignmentID, r.ApprovalID)
	item["payload"] = map[string]string{"S": string(payload)}
	if _, err := decodeStoredToolApproval(item, r.TaskID); err != nil {
		return err
	}
	put := &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: item, ConditionExpression: "attribute_not_exists(pk)"}
	if expected != nil {
		previous, err := json.Marshal(expected)
		if err != nil {
			return err
		}
		put.ConditionExpression = "payload = :expected"
		put.ExpressionAttributeValues = map[string]map[string]string{":expected": {"S": string(previous)}}
	}
	check := &dynamoDBTransactWriteConditionCheckAction{
		TableName:           s.tableName,
		Key:                 map[string]map[string]string{"pk": {"S": dynamoDBAssignmentProjectionPK(r.AssignmentID)}, "sk": {"S": dynamoDBAssignmentProjectionSK}},
		ConditionExpression: "last_event_seq = :seq AND assignment_state = :state",
		ExpressionAttributeValues: map[string]map[string]string{
			":seq":   {"N": strconv.FormatInt(projection.LastEventSeq, 10)},
			":state": {"S": string(projection.Assignment.State)},
		},
	}
	_, err = s.assignmentContextRequest(ctx, dynamoDBTransactWriteTarget, struct {
		TransactItems []dynamoDBTransactWriteItem
	}{[]dynamoDBTransactWriteItem{{Put: put}, {ConditionCheck: check}}})
	if isToolApprovalWriteConflict(err) {
		return errToolApprovalConflict
	}
	return err
}

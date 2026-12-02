package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
)

func (s *DynamoDBAssignmentOperationStore) LoadToolApproval(ctx context.Context, taskID, assignmentID, approvalID string) (storedToolApproval, bool, error) {
	body, err := s.assignmentContextRequest(ctx, dynamoDBGetItemTarget, struct {
		TableName      string
		ConsistentRead bool
		Key            map[string]map[string]string
	}{s.tableName, true, toolApprovalDynamoKey(taskID, assignmentID, approvalID)})
	if err != nil {
		return storedToolApproval{}, false, err
	}
	var response struct{ Item map[string]map[string]string }
	if err := json.Unmarshal(body, &response); err != nil {
		return storedToolApproval{}, false, err
	}
	if len(response.Item) == 0 {
		return storedToolApproval{}, false, nil
	}
	record, err := decodeStoredToolApproval(response.Item, taskID)
	if err == nil && (record.Request.AssignmentID != assignmentID || record.Request.ApprovalID != approvalID) {
		err = errors.New("tool approval identity mismatch")
	}
	return record, err == nil, err
}

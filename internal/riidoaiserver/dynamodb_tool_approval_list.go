package riidoaiserver

import (
	"context"
	"encoding/json"
)

func (s *DynamoDBAssignmentOperationStore) ListStoredToolApprovals(ctx context.Context, taskID string) ([]storedToolApproval, error) {
	var records []storedToolApproval
	var start map[string]map[string]string
	for {
		body, err := s.assignmentContextRequest(ctx, dynamoDBQueryTarget, struct {
			TableName                 string
			ConsistentRead            bool
			KeyConditionExpression    string
			ExpressionAttributeValues map[string]map[string]string
			ExclusiveStartKey         map[string]map[string]string `json:"ExclusiveStartKey,omitempty"`
		}{s.tableName, true, "pk = :pk AND begins_with(sk, :approval)", map[string]map[string]string{
			":pk": {"S": "TOOL_APPROVAL#" + taskID}, ":approval": {"S": "APPROVAL#"},
		}, start})
		if err != nil {
			return nil, err
		}
		var response struct {
			Items            []map[string]map[string]string
			LastEvaluatedKey map[string]map[string]string
		}
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, err
		}
		for _, item := range response.Items {
			record, err := decodeStoredToolApproval(item, taskID)
			if err != nil {
				return nil, err
			}
			records = append(records, record)
		}
		if len(response.LastEvaluatedKey) == 0 {
			return records, nil
		}
		start = response.LastEvaluatedKey
	}
}

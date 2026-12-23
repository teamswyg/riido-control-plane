package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
)

func (s *DynamoDBAssignmentOperationStore) readReplayImages(ctx context.Context, creds AWSCredentials, batch []*AssignmentOperationRecord) error {
	gets := make([]any, 0, len(batch))
	for _, r := range batch {
		key := map[string]map[string]string{"pk": {"S": dynamoDBAssignmentOperationPK}, "sk": {"S": assignmentOperationSortKey(*r)}}
		gets = append(gets, map[string]any{"Get": map[string]any{"TableName": s.tableName, "Key": key, "ProjectionExpression": "pk, sk, assignment_json"}})
	}
	payload, err := json.Marshal(map[string]any{"TransactItems": gets})
	if err != nil {
		return err
	}
	body, err := loadDynamoDBAssignmentOperationPage(ctx, dynamoDBRequest{
		endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBSnapshotTransactGetTarget,
		payload: payload, credentials: creds, httpClient: s.httpClient, now: s.now,
	})
	if err != nil {
		return err
	}
	var result struct {
		Responses []struct{ Item map[string]map[string]string }
	}
	if json.Unmarshal(body, &result) != nil || len(result.Responses) != len(batch) {
		return errors.New("incomplete replay image batch")
	}
	for i, resp := range result.Responses {
		r := batch[i]
		if dynamoDBStringValue(resp.Item, "pk") != dynamoDBAssignmentOperationPK || dynamoDBStringValue(resp.Item, "sk") != assignmentOperationSortKey(*r) {
			return errors.New("missing or reordered replay image")
		}
		if err := json.Unmarshal([]byte(dynamoDBStringValue(resp.Item, "assignment_json")), &r.Assignment); err != nil {
			return err
		}
		if err := validateAssignmentOperationRecord(*r); err != nil {
			return err
		}
	}
	return nil
}

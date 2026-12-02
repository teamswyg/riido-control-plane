package riidoaiserver

import (
	"context"
	"encoding/json"
)

type (
	sessionDynamoItem   = map[string]map[string]string
	externalSessionPage struct {
		Items            []sessionDynamoItem
		LastEvaluatedKey sessionDynamoItem
	}
)

func (s *DynamoDBAssignmentOperationStore) externalPage(ctx context.Context, creds AWSCredentials, pk string, cursor sessionDynamoItem, limit int) (externalSessionPage, error) {
	body, err := json.Marshal(struct {
		TableName                 string
		ConsistentRead            bool
		KeyConditionExpression    string
		ExpressionAttributeValues sessionDynamoItem
		ExclusiveStartKey         sessionDynamoItem `json:",omitempty"`
		Limit                     int
	}{s.tableName, true, "pk = :pk", sessionDynamoItem{":pk": {"S": pk}}, cursor, limit})
	if err != nil {
		return externalSessionPage{}, err
	}
	raw, err := doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBQueryTarget, payload: body, credentials: creds, httpClient: s.httpClient, now: s.now})
	var result externalSessionPage
	if err == nil {
		err = json.Unmarshal(raw, &result)
	}
	return result, err
}

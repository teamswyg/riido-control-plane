package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// One bounded read per replica, regardless of the number of subscribed devices.
// Hints never contain content, grant execution or bypass the authorized snapshot.
// A truncated page is a degraded signal, not a cursor: retain normal reconciliation.
func (s *DynamoDBAssignmentOperationStore) recentAssignmentHints(ctx context.Context, creds *AWSCredentials, since time.Time) (map[string]string, error) {
	credentials, err := cachedAWSCredentials(ctx, s.now, s.credentialsProvider, creds)
	if err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]any{
		"TableName": s.tableName, "ConsistentRead": true, "ScanIndexForward": false, "Limit": 16,
		"KeyConditionExpression": "pk = :pk AND sk >= :start",
		"ProjectionExpression":   "sk, operation_agent_id, assignment_state",
		"ExpressionAttributeValues": map[string]map[string]string{
			":pk": {"S": dynamoDBAssignmentOperationPK}, ":start": {"S": assignmentOperationKey(since, 0, "")},
		},
	})
	if err != nil {
		return nil, err
	}
	body, err := doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBQueryTarget, payload: payload, credentials: credentials, httpClient: s.httpClient, now: s.now})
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
	hints := map[string]string{}
	for _, row := range response.Items {
		id := dynamoDBStringValue(row, "operation_agent_id")
		state := AssignmentState(dynamoDBStringValue(row, "assignment_state"))
		if id != "" && (state == AssignmentQueued || state == AssignmentCancelling || isTerminal(state)) {
			hints[dynamoDBStringValue(row, "sk")] = id
		}
	}
	if len(response.LastEvaluatedKey) > 0 {
		return hints, errors.New("assignment hint window truncated")
	}
	return hints, nil
}

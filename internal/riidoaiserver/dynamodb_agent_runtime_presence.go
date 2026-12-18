package riidoaiserver

import (
	"context"
	"encoding/json"
	"strconv"
)

func (s *DynamoDBAIAgentClientSnapshot) saveRuntimePresence(ctx context.Context, record agentRuntimePresence) error {
	select {
	case <-s.done:
		return errDynamoDBAIAgentClientSnapshotClosed()
	default:
	}
	credentials, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return err
	}
	body, err := json.Marshal(record)
	if err != nil {
		return err
	}
	observed := strconv.FormatInt(record.ObservedAt.UnixNano(), 10)
	payload, err := json.Marshal(map[string]any{
		"TableName": s.tableName, "Item": map[string]map[string]string{
			"pk": {"S": record.Key}, "sk": {"S": "CURRENT"}, "record_json": {"S": string(body)}, "observed_at_ns": {"N": observed},
		}, "ConditionExpression": runtimePresenceWriteFence, "ExpressionAttributeValues": map[string]map[string]string{":observed": {"N": observed}},
	})
	if err != nil {
		return err
	}
	_, err = doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBPutItemTarget, payload: payload, credentials: credentials, httpClient: s.httpClient, now: s.now})
	if projectionConditionFailed(err) {
		return nil
	} // A newer accepted observation already won.
	return err
}

func (s *DynamoDBAIAgentClientSnapshot) loadRuntimePresence(ctx context.Context, key string) (agentRuntimePresence, bool, error) {
	select {
	case <-s.done:
		return agentRuntimePresence{}, false, errDynamoDBAIAgentClientSnapshotClosed()
	default:
	}
	credentials, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return agentRuntimePresence{}, false, err
	}
	payload, err := json.Marshal(map[string]any{"TableName": s.tableName, "ConsistentRead": true, "Key": map[string]map[string]string{"pk": {"S": key}, "sk": {"S": "CURRENT"}}})
	if err != nil {
		return agentRuntimePresence{}, false, err
	}
	body, err := doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBGetItemTarget, payload: payload, credentials: credentials, httpClient: s.httpClient, now: s.now})
	if err != nil {
		return agentRuntimePresence{}, false, err
	}
	var response struct{ Item map[string]map[string]string }
	if err := json.Unmarshal(body, &response); err != nil {
		return agentRuntimePresence{}, false, err
	}
	if len(response.Item) == 0 {
		return agentRuntimePresence{}, false, nil
	}
	var record agentRuntimePresence
	if err := json.Unmarshal([]byte(dynamoDBStringValue(response.Item, "record_json")), &record); err != nil {
		return record, false, err
	}
	record.Key = key
	return record, true, nil
}

package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
)

// Use the existing transactional read permission. Ten maximum-sized items
// fit in the same response budget as the snapshot chunk reader.
func (s *DynamoDBAIAgentClientSnapshot) loadRuntimePresences(ctx context.Context, keys []string) map[string]agentRuntimePresence {
	result := make(map[string]agentRuntimePresence, len(keys))
	if len(keys) == 0 || ctx.Err() != nil {
		return result
	}
	select {
	case <-s.done:
		return result
	default:
	}
	creds, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return result
	}
	keys = slices.Clone(keys)
	slices.Sort(keys)
	for batch := range slices.Chunk(slices.Compact(keys), 10) {
		if ctx.Err() != nil {
			break
		}
		_ = s.readRuntimePresenceBatch(ctx, creds, batch, result)
	}
	return result
}

func (s *DynamoDBAIAgentClientSnapshot) readRuntimePresenceBatch(ctx context.Context, creds AWSCredentials, keys []string, result map[string]agentRuntimePresence) error {
	actions := make([]any, 0, len(keys))
	for _, key := range keys {
		actions = append(actions, map[string]any{"Get": map[string]any{"TableName": s.tableName, "Key": map[string]map[string]string{"pk": {"S": key}, "sk": {"S": "CURRENT"}}}})
	}
	payload, err := json.Marshal(map[string]any{"TransactItems": actions})
	if err != nil {
		return err
	}
	body, err := doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBSnapshotTransactGetTarget, payload: payload, credentials: creds, httpClient: s.httpClient, now: s.now})
	if err != nil {
		return err
	}
	var out struct {
		Responses []struct{ Item map[string]map[string]string }
	}
	if json.Unmarshal(body, &out) != nil || len(out.Responses) != len(keys) {
		return errors.New("invalid presence response")
	}
	for i, response := range out.Responses {
		item := response.Item
		if dynamoDBStringValue(item, "pk") != keys[i] || dynamoDBStringValue(item, "sk") != "CURRENT" {
			continue
		}
		var record agentRuntimePresence
		if json.Unmarshal([]byte(dynamoDBStringValue(item, "record_json")), &record) != nil {
			continue
		}
		record.Key = keys[i]
		result[record.Key] = record
	}
	return nil
}

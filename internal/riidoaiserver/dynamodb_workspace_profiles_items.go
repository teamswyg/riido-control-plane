package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
)

func (s *DynamoDBAIAgentClientSnapshot) readWorkspaceProfileItems(ctx context.Context, credentials AWSCredentials) ([]map[string]map[string]string, error) {
	keys := []string{dynamoDBAIAgentClientSnapshotSK}
	for _, name := range workspaceProfilesPartNames {
		keys = append(keys, dynamoDBAIAgentClientSnapshotPartSK(name))
	}
	actions := make([]any, 0, len(keys))
	for _, key := range keys {
		actions = append(actions, map[string]any{"Get": map[string]any{"TableName": s.tableName, "Key": map[string]map[string]string{
			"pk": {"S": dynamoDBAIAgentClientSnapshotPK}, "sk": {"S": key},
		}}})
	}
	payload, err := json.Marshal(map[string]any{"TransactItems": actions})
	if err != nil {
		return nil, err
	}
	body, err := doDynamoDBJSON(ctx, dynamoDBRequest{
		endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region,
		target: dynamoDBSnapshotTransactGetTarget, payload: payload, credentials: credentials,
		httpClient: s.httpClient, now: s.now, traceAttrs: s.snapshotLoadTraceAttrs(),
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Responses []struct{ Item map[string]map[string]string }
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	if len(result.Responses) != len(keys) {
		return nil, errors.New("incomplete workspace profiles snapshot response")
	}
	items := make([]map[string]map[string]string, 0, len(keys))
	for _, read := range result.Responses {
		if len(read.Item) != 0 {
			items = append(items, read.Item)
		}
	}
	return items, nil
}

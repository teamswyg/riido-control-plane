package riidoaiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

func (s *DynamoDBAssignmentOperationStore) load(ctx context.Context, credentials AWSCredentials) ([]AssignmentOperationRecord, error) {
	compact, _ := ctx.Value(startupReplayKey{}).(bool)
	decode := assignmentOperationRecordFromDynamoDBItem
	if compact {
		decode = startupReplayRecord
	}
	var records []AssignmentOperationRecord
	last := make(map[string]int)
	var startKey map[string]map[string]string
	for {
		payload, err := s.queryPayload(startKey, compact)
		if err != nil {
			return nil, err
		}
		body, err := loadDynamoDBAssignmentOperationPage(ctx, dynamoDBRequest{
			endpoint:     s.endpoint,
			endpointHost: s.endpointHost,
			region:       s.region,
			target:       dynamoDBQueryTarget,
			payload:      payload,
			credentials:  credentials,
			httpClient:   s.httpClient,
			now:          s.now,
		})
		if err != nil {
			return nil, err
		}
		if len(bytes.TrimSpace(body)) == 0 {
			body = []byte(`{}`)
		}
		var response struct {
			Items            []map[string]map[string]string `json:"Items"`
			LastEvaluatedKey map[string]map[string]string   `json:"LastEvaluatedKey"`
		}
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("decode DynamoDB assignment operation query response: %w", err)
		}
		for _, item := range response.Items {
			record, err := decode(item)
			if err != nil {
				return nil, err
			}
			shareReplayText(records, last, &record.Assignment)
			records = append(records, record)
		}
		if len(response.LastEvaluatedKey) == 0 {
			if compact {
				if err := s.hydrateStartup(ctx, credentials, records); err != nil {
					return nil, err
				}
			}
			return records, nil
		}
		startKey = response.LastEvaluatedKey
		if err := paceDynamoDBAssignmentOperationReplay(ctx); err != nil {
			return nil, err
		}
	}
}

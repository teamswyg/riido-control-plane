package riidoaiserver

import (
	"context"
	"encoding/json"
	"strconv"
	"time"
)

func (s *DynamoDBAIAgentClientSnapshot) saveRuntimePresence(ctx context.Context, record agentRuntimePresence) error {
	err := s.writeRuntimePresence(ctx, record, time.Time{})
	if projectionConditionFailed(err) {
		return nil
	}
	return err
}

const runtimePresenceRenewFence = "observed_at_ns = :previous AND observed_at_ns < :observed"

func (s *DynamoDBAIAgentClientSnapshot) writeRuntimePresence(ctx context.Context, record agentRuntimePresence, previous time.Time) error {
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
	fence := runtimePresenceWriteFence
	values := map[string]map[string]string{":observed": {"N": observed}}
	if !previous.IsZero() {
		fence = runtimePresenceRenewFence
		values[":previous"] = map[string]string{"N": strconv.FormatInt(previous.UnixNano(), 10)}
	}
	payload, err := json.Marshal(map[string]any{
		"TableName": s.tableName, "Item": map[string]map[string]string{
			"pk": {"S": record.Key}, "sk": {"S": "CURRENT"}, "record_json": {"S": string(body)}, "observed_at_ns": {"N": observed},
		}, "ConditionExpression": fence, "ExpressionAttributeValues": values,
	})
	if err != nil {
		return err
	}
	_, err = doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBPutItemTarget, payload: payload, credentials: credentials, httpClient: s.httpClient, now: s.now})

	return err
}

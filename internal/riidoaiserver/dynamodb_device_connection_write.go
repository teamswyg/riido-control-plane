package riidoaiserver

import (
	"context"
	"encoding/json"
	"maps"
	"strconv"
	"time"
)

const deviceConnectionCondition = "version = :expected AND part_hashes_json = :snapshot_hashes"

// Keep CURRENT's unknown fields and conversation format guard verbatim.
// A version check alone cannot fence a writer with a stale local version.
func (s *DynamoDBAIAgentClientSnapshot) writeDeviceConnection(ctx context.Context, creds AWSCredentials, d *deviceConnectionDelta) error {
	changes := map[string]any{dynamoDBAIAgentClientSnapshotPartDeviceConnections: d.snapshot.DeviceConnectionGrants}
	if d.devicesChanged {
		changes[dynamoDBAIAgentClientSnapshotPartDevices] = d.snapshot.Devices
	}
	return s.writeDeviceParts(ctx, creds, d, changes)
}

func (s *DynamoDBAIAgentClientSnapshot) writeDeviceParts(ctx context.Context, creds AWSCredentials, d *deviceConnectionDelta, changes map[string]any) error {
	old := dynamoDBStringValue(d.current, "part_hashes_json")
	var hashes map[string]json.RawMessage
	if err := json.Unmarshal([]byte(old), &hashes); err != nil {
		return err
	}
	if hashes == nil {
		return errAIAgentSnapshotConflict
	}
	d.snapshot.SavedAt = s.now().UTC()
	writes := make([]dynamoDBTransactWriteItem, 0, len(changes)+1)
	for name, value := range changes {
		part, err := encodeDynamoDBAIAgentClientSnapshotPart(name, value)
		if err != nil {
			return err
		}
		hashes[name] = json.RawMessage(strconv.Quote(part.hash))
		items, err := conversationPartItems(d.snapshot, part)
		if err != nil {
			return err
		}
		items, err = s.stageConversationChunks(ctx, items, creds)
		if err != nil {
			return err
		}
		for _, item := range items {
			writes = append(writes, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: item}})
		}
	}
	manifest, err := json.Marshal(hashes)
	if err != nil {
		return err
	}
	current := maps.Clone(d.current)
	current["part_hashes_json"] = map[string]string{"S": string(manifest)}
	current["version"] = map[string]string{"N": strconv.FormatInt(d.snapshot.Version+1, 10)}
	current["saved_at"] = map[string]string{"S": d.snapshot.SavedAt.Format(time.RFC3339Nano)}
	writes = append(writes, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{
		TableName: s.tableName, Item: current, ConditionExpression: deviceConnectionCondition,
		ExpressionAttributeValues: map[string]map[string]string{":expected": {"N": strconv.FormatInt(d.snapshot.Version, 10)}, ":snapshot_hashes": {"S": old}},
	}})
	payload, err := json.Marshal(struct{ TransactItems []dynamoDBTransactWriteItem }{writes})
	if err != nil {
		return err
	}
	_, err = doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBTransactWriteTarget, payload: payload, credentials: creds, httpClient: s.httpClient, now: s.now})
	if err != nil && isDynamoDBTransactionContention(err) {
		return errAIAgentSnapshotConflict
	}
	return err
}

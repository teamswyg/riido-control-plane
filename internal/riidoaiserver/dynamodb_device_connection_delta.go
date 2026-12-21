package riidoaiserver

import (
	"context"
	"encoding/json"
	"maps"
	"strconv"
	"time"
)

type deviceConnectionDelta struct {
	current        map[string]map[string]string
	snapshot       AIAgentClientSnapshot
	devicesChanged bool
}

func (d *deviceConnectionDelta) addWorkspace(device DeviceRecord, workspace string) {
	for i := range d.snapshot.Devices {
		stored := &d.snapshot.Devices[i]
		if stored.DeviceID != device.DeviceID {
			continue
		}
		if !deviceConnectedToWorkspace(*stored, workspace) {
			stored.ConnectedWorkspaceIDs = addConnectedWorkspace(stored.ConnectedWorkspaceIDs, workspace)
			d.devicesChanged = true
		}
		return
	}
	d.snapshot.Devices = append(d.snapshot.Devices, device)
	d.devicesChanged = true
}

func (s *DynamoDBAIAgentClientSnapshot) readDeviceConnection(ctx context.Context, creds AWSCredentials) (*deviceConnectionDelta, error) {
	parts := []string{dynamoDBAIAgentClientSnapshotPartDeviceCredentials, dynamoDBAIAgentClientSnapshotPartDevices, dynamoDBAIAgentClientSnapshotPartDeviceConnections}
	ctx = context.WithValue(ctx, aiAgentReadPartsContextKey{}, parts)
	items, err := s.readMembershipCommit(ctx, nil, creds)
	if err != nil {
		return nil, err
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if current == nil || dynamoDBAIAgentClientSnapshotItemIsLegacy(current) {
		return nil, nil
	}
	var hashes map[string]string
	if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
		return nil, err
	}
	if hashes[dynamoDBAIAgentClientSnapshotPartDevices] == "" || hashes[dynamoDBAIAgentClientSnapshotPartDeviceCredentials] == "" {
		return nil, errAIAgentSnapshotConflict
	}
	snapshot, _, err := decodeAgentReadProjection(ctx, items, parts, nil)
	if err != nil {
		return nil, err
	}
	return &deviceConnectionDelta{current: current, snapshot: snapshot}, nil
}

const deviceConnectionCondition = "version = :expected AND part_hashes_json = :snapshot_hashes"

// Keep CURRENT's unknown fields and conversation format guard verbatim.
// A version check alone cannot fence a writer with a stale local version.
func (s *DynamoDBAIAgentClientSnapshot) writeDeviceConnection(ctx context.Context, creds AWSCredentials, d *deviceConnectionDelta) error {
	old := dynamoDBStringValue(d.current, "part_hashes_json")
	var hashes map[string]json.RawMessage
	if err := json.Unmarshal([]byte(old), &hashes); err != nil {
		return err
	}
	if hashes == nil {
		return errAIAgentSnapshotConflict
	}
	changes := map[string]any{dynamoDBAIAgentClientSnapshotPartDeviceConnections: d.snapshot.DeviceConnectionGrants}
	if d.devicesChanged {
		changes[dynamoDBAIAgentClientSnapshotPartDevices] = d.snapshot.Devices
	}
	d.snapshot.SavedAt = s.now().UTC()
	writes := make([]dynamoDBTransactWriteItem, 0, len(changes)+1)
	for name, value := range changes {
		part, err := encodeDynamoDBAIAgentClientSnapshotPart(name, value)
		if err != nil {
			return err
		}
		hashes[name] = json.RawMessage(strconv.Quote(part.hash))
		writes = append(writes, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: dynamoDBAIAgentClientSnapshotPartItem(d.snapshot, part)}})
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

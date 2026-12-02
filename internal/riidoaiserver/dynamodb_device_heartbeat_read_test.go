package riidoaiserver

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDynamoDBDeviceHeartbeatReadsOneCommittedAuthorizationSnapshot(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	snapshot, _, _ := deviceHeartbeatTestSnapshot(t)
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	drainSnapshotRequests(f.requests)
	beforeHashes, err := json.Marshal(f.store.partHashes)
	if err != nil {
		t.Fatal(err)
	}
	loaded, found, err := f.store.loadDeviceHeartbeatSnapshot(t.Context())
	if err != nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	if !reflect.DeepEqual(loaded.DeviceCredentials, snapshot.DeviceCredentials) ||
		!reflect.DeepEqual(loaded.Devices, snapshot.Devices) || !reflect.DeepEqual(loaded.Daemons, snapshot.Daemons) ||
		!reflect.DeepEqual(loaded.Agents, snapshot.Agents) || loaded.TaskThreads != nil || loaded.Events != nil {
		t.Fatal("authorization snapshot changed authority or loaded unrelated history")
	}
	if len(f.requests) != 1 {
		t.Fatalf("request count=%d want 1", len(f.requests))
	}
	req := <-f.requests
	if req.header.Get("X-Amz-Target") != dynamoDBSnapshotTransactGetTarget {
		t.Fatal("authorization read was not atomic")
	}
	var payload struct {
		TransactItems []struct {
			Get struct{ Key map[string]map[string]string }
		}
	}
	if err := json.Unmarshal(req.body, &payload); err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for _, item := range payload.TransactItems {
		keys = append(keys, dynamoDBStringValue(item.Get.Key, "sk"))
	}
	want := []string{dynamoDBAIAgentClientSnapshotSK}
	for _, part := range deviceHeartbeatSnapshotParts {
		want = append(want, dynamoDBAIAgentClientSnapshotPartSK(part))
	}
	if !reflect.DeepEqual(keys, want) {
		t.Fatalf("unexpected authorization read keys: %v", keys)
	}
	afterHashes, err := json.Marshal(f.store.partHashes)
	if err != nil || string(beforeHashes) != string(afterHashes) {
		t.Fatal("read-only authorization changed snapshot write fences")
	}
}

func TestDynamoDBDeviceHeartbeatLegacyReadDoesNotMigrateOrWrite(t *testing.T) {
	snapshot, _, _ := deviceHeartbeatTestSnapshot(t)
	body, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	items := map[string]map[string]map[string]string{
		dynamoDBAIAgentClientSnapshotSK: {
			"pk": {"S": dynamoDBAIAgentClientSnapshotPK}, "sk": {"S": dynamoDBAIAgentClientSnapshotSK},
			"schema_version": {"S": AIAgentClientPersistenceSchemaVersion}, "snapshot_json": {"S": string(body)},
		},
	}
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), items, nil)
	defer f.close()
	loaded, found, err := f.store.loadDeviceHeartbeatSnapshot(t.Context())
	if err != nil || !found || !reflect.DeepEqual(loaded.DeviceCredentials, snapshot.DeviceCredentials) {
		t.Fatalf("legacy found=%v err=%v", found, err)
	}
	if len(f.requests) != 1 || (<-f.requests).header.Get("X-Amz-Target") != dynamoDBSnapshotTransactGetTarget {
		t.Fatal("legacy authorization performed an extra request or write")
	}
}

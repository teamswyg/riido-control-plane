package riidoaiserver

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestFreshMembershipSnapshotLegacyRemainsReadable(t *testing.T) {
	now := fixedSnapshotTestNow()
	legacy := snapshotTestRecord(now)
	legacy.NextDeviceCredentialSeq = 7
	legacy.NextDaemonCommand = 9
	body, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	items := map[string]map[string]map[string]string{
		dynamoDBAIAgentClientSnapshotSK: {
			"pk":             {"S": dynamoDBAIAgentClientSnapshotPK},
			"sk":             {"S": dynamoDBAIAgentClientSnapshotSK},
			"schema_version": {"S": AIAgentClientPersistenceSchemaVersion},
			"snapshot_json":  {"S": string(body)},
		},
	}
	f := newSnapshotDynamoDBFixture(t, now, items, nil)
	defer f.close()
	ctx := context.WithValue(context.Background(), taskAgentFreshSnapshotContextKey{}, true)
	loaded, found, err := f.store.LoadAIAgentClientSnapshot(ctx)
	if err != nil || !found {
		t.Fatalf("legacy found=%v err=%v", found, err)
	}
	if loaded.NextDeviceCredentialSeq != 7 || loaded.NextDaemonCommand != 9 || !reflect.DeepEqual(loaded.Agents, legacy.Agents) {
		t.Fatal("fresh read changed legacy snapshot data")
	}
}

func TestFreshMembershipSnapshotRejectsCorruptPart(t *testing.T) {
	now := fixedSnapshotTestNow()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	if err := f.store.SaveAIAgentClientSnapshot(context.Background(), snapshotTestRecord(now)); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.items[dynamoDBAIAgentClientSnapshotPartSK(dynamoDBAIAgentClientSnapshotPartAgents)]["part_gzip"] = map[string]string{"S": "corrupt"}
	f.mu.Unlock()
	ctx := context.WithValue(context.Background(), taskAgentFreshSnapshotContextKey{}, true)
	if _, _, err := f.store.LoadAIAgentClientSnapshot(ctx); err == nil {
		t.Fatal("fresh read accepted a corrupt part")
	}
}

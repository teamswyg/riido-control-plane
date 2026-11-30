package riidoaiserver

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestFreshMembershipSnapshotReadsOneAtomicSnapshot(t *testing.T) {
	now := fixedSnapshotTestNow()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	if err := f.store.SaveAIAgentClientSnapshot(context.Background(), snapshotTestRecord(now)); err != nil {
		t.Fatal(err)
	}
	expected, ok, err := f.store.LoadAIAgentClientSnapshot(context.Background())
	if err != nil || !ok {
		t.Fatalf("baseline found=%v err=%v", ok, err)
	}
	drainSnapshotRequests(f.requests)
	ctx := context.WithValue(context.Background(), taskAgentFreshSnapshotContextKey{}, true)
	loaded, ok, err := f.store.LoadAIAgentClientSnapshot(ctx)
	if err != nil || !ok {
		t.Fatalf("fresh snapshot found=%v err=%v", ok, err)
	}
	if !reflect.DeepEqual(loaded, expected) {
		t.Fatal("fresh atomic read changed the snapshot")
	}
	queries, atomicReads, writes := 0, 0, 0
	for len(f.requests) > 0 {
		req := <-f.requests
		switch req.header.Get("X-Amz-Target") {
		case dynamoDBQueryTarget:
			queries++
		case dynamoDBSnapshotTransactGetTarget:
			atomicReads++
		default:
			writes++
		}
	}
	if queries != 0 || atomicReads != 1 || writes != 0 {
		t.Fatalf("fresh snapshot requests: queries=%d atomic_reads=%d writes=%d; want 0/1/0", queries, atomicReads, writes)
	}
}

func TestFreshMembershipSnapshotMissingIsNotFound(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	ctx := context.WithValue(context.Background(), taskAgentFreshSnapshotContextKey{}, true)
	_, found, err := f.store.LoadAIAgentClientSnapshot(ctx)
	if err != nil || found {
		t.Fatalf("missing snapshot found=%v err=%v", found, err)
	}
}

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

func TestFreshMembershipSnapshotKeepsAdditionalManifestPartsReadable(t *testing.T) {
	now := fixedSnapshotTestNow()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	if err := f.store.SaveAIAgentClientSnapshot(context.Background(), snapshotTestRecord(now)); err != nil {
		t.Fatal(err)
	}
	raw := []byte("{\"fixture\":true}")
	compressed, err := gzipBase64(raw)
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	manifest := f.items[dynamoDBAIAgentClientSnapshotSK]
	hashes := map[string]string{}
	if err := json.Unmarshal([]byte(dynamoDBStringValue(manifest, "part_hashes_json")), &hashes); err != nil {
		f.mu.Unlock()
		t.Fatal(err)
	}
	hashes["ADDITIONAL_PART"] = sha256Hex(raw)
	encoded, err := json.Marshal(hashes)
	if err != nil {
		f.mu.Unlock()
		t.Fatal(err)
	}
	manifest["part_hashes_json"] = map[string]string{"S": string(encoded)}
	f.items[dynamoDBAIAgentClientSnapshotPartSK("ADDITIONAL_PART")] = map[string]map[string]string{
		"pk": {"S": dynamoDBAIAgentClientSnapshotPK}, "sk": {"S": dynamoDBAIAgentClientSnapshotPartSK("ADDITIONAL_PART")},
		"part_name": {"S": "ADDITIONAL_PART"}, "part_hash": {"S": sha256Hex(raw)}, "part_gzip": {"S": compressed},
	}
	f.mu.Unlock()
	ctx := context.WithValue(context.Background(), taskAgentFreshSnapshotContextKey{}, true)
	_, found, err := f.store.LoadAIAgentClientSnapshot(ctx)
	if err != nil || !found {
		t.Fatalf("additional manifest part: found=%v err=%v", found, err)
	}
}

package riidoaiserver

import (
	"context"
	"encoding/json"
	"testing"
)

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

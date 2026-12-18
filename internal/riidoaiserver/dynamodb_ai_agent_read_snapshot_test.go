package riidoaiserver

import (
	"maps"
	"reflect"
	"testing"
)

func TestReadOnlySnapshotPreservesWriterBaselinesAndSeesOtherReplica(t *testing.T) {
	now := fixedSnapshotTestNow()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	snapshot := snapshotTestRecord(now)
	snapshot.Version = 1
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	hashes := maps.Clone(f.store.partHashes)
	baseline := f.store.onboardingBaseline
	other := newSnapshotDynamoDBStore(t, now, f.server.URL, nil)
	defer other.Close()
	snapshot.ExpectedVersion, snapshot.Version = 1, 2
	snapshot.Agents[0].Name = "replica commit"
	if err := other.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	loaded, ok, err := f.store.loadReadOnlySnapshot(t.Context())
	if err != nil || !ok || loaded.Version != 2 || loaded.Agents[0].Name != "replica commit" {
		t.Fatalf("fresh committed read: found=%t err=%v version=%d", ok, err, loaded.Version)
	}
	if !reflect.DeepEqual(hashes, f.store.partHashes) || !reflect.DeepEqual(baseline, f.store.onboardingBaseline) {
		t.Fatal("read changed actor save baselines")
	}
}

func TestReadOnlySnapshotRejectsMissingAndCorruptConversationChunks(t *testing.T) {
	for _, corrupt := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing", true: "corrupt"}[corrupt], func(t *testing.T) {
			f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
			defer f.close()
			if err := f.store.SaveAIAgentClientSnapshot(t.Context(), conversationSnapshotForTest(200)); err != nil {
				t.Fatal(err)
			}
			f.mu.Lock()
			changed := false
			for key, item := range f.items {
				if dynamoDBStringValue(item, "pk") == conversationChunkPK {
					if corrupt {
						item["body"]["S"] = "corrupt"
					} else {
						delete(f.items, key)
					}
					changed = true
					break
				}
			}
			f.mu.Unlock()
			if !changed {
				t.Fatal("fixture did not create chunks")
			}
			if _, _, err := f.store.loadReadOnlySnapshot(t.Context()); err == nil {
				t.Fatal("partial history published")
			}
		})
	}
}

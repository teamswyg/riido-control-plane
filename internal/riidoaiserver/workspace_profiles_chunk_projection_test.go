package riidoaiserver

import (
	"reflect"
	"sync"
	"testing"
)

func TestWorkspaceProfilesReadChunkedThreads(t *testing.T) {
	now := fixedSnapshotTestNow()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	snapshot := chunkedThreadSnapshotForTest(t)
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	var readers sync.WaitGroup
	for range 3 {
		readers.Go(func() {
			projection, found, err := f.store.loadWorkspaceProfilesSnapshot(t.Context())
			if err != nil || !found || !reflect.DeepEqual(projection.TaskThreads, snapshot.TaskThreads) {
				t.Errorf("chunked projection mismatch: found=%t err=%v", found, err)
			}
		})
	}
	readers.Wait()

	f.mu.Lock()
	part := f.items[dynamoDBAIAgentClientSnapshotPartSK(dynamoDBAIAgentClientSnapshotPartTaskThreads)]
	hashes, err := conversationChunkHashes(part)
	if err != nil || len(hashes) == 0 {
		f.mu.Unlock()
		t.Fatalf("missing thread manifest: %v", err)
	}
	var key string
	var item map[string]map[string]string
	for k, candidate := range f.items {
		if dynamoDBStringValue(candidate, "pk") == conversationChunkPK && dynamoDBStringValue(candidate, "sk") == hashes[0] {
			key, item = k, candidate
			break
		}
	}
	if item == nil {
		f.mu.Unlock()
		t.Fatal("missing fixture chunk")
	}
	delete(f.items, key)
	f.mu.Unlock()
	if _, _, err := f.store.loadWorkspaceProfilesSnapshot(t.Context()); err == nil {
		t.Fatal("projection accepted a missing thread chunk")
	}
	f.mu.Lock()
	item["body"]["S"] = "corrupt"
	f.items[key] = item
	f.mu.Unlock()
	if _, _, err := f.store.loadWorkspaceProfilesSnapshot(t.Context()); err == nil {
		t.Fatal("projection accepted a corrupt thread chunk")
	}
}

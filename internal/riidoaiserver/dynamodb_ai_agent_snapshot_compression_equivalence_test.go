package riidoaiserver

import (
	"reflect"
	"testing"
)

func TestSnapshotCompressionCachePreservesEncodedOutput(t *testing.T) {
	store := &DynamoDBAIAgentClientSnapshot{}
	snapshot := conversationSnapshotForTest(200)
	var previous map[string]string
	for step := range 3 {
		if step == 2 {
			snapshot.TaskThreadMessages["thread"][0].Body += " updated"
		}
		got, hashes, bytes, err := store.encodeSnapshot(snapshot, previous)
		if err != nil {
			t.Fatal(err)
		}
		want, wantHashes, wantBytes, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, previous)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(hashes, wantHashes) || bytes != wantBytes {
			t.Fatalf("cached encoding changed items, hashes or encodedBytes at step %d", step)
		}
		previous = hashes
	}
	if len(store.compressionCache.parts) != len(dynamoDBAIAgentClientSnapshotPartNames) {
		t.Fatal("cache did not retain exactly one encoding per fixed snapshot part")
	}
}

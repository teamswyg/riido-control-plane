package riidoaiserver

import (
	"errors"
	"reflect"
	"testing"
)

func TestReplayWindowStorageCompatibility(t *testing.T) {
	for _, count := range []int{1, 130, 200} {
		s := replayWindowFixture(t, count)
		items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(s, nil)
		if err != nil {
			t.Fatal(err)
		}
		part := dynamoDBAIAgentClientSnapshotItemsByPart(items)[dynamoDBAIAgentClientSnapshotPartEvents]
		inline := dynamoDBStringValue(part, "part_gzip") != ""
		if inline != (count < 200) {
			t.Fatalf("events=%d inline=%t", count, inline)
		}
		got, _, err := decodeSplitDynamoDBAIAgentClientSnapshot(items)
		if err != nil || !reflect.DeepEqual(got.Events, s.Events) {
			t.Fatalf("events=%d err=%v", count, err)
		}
		if inline {
			continue
		}
		hashes, err := conversationChunkHashes(part)
		if err != nil || len(hashes) < 2 {
			t.Fatal("large events must be split")
		}
		for _, item := range items {
			if dynamoDBStringValue(item, "pk") == conversationChunkPK {
				item["body"]["S"] = "corrupt"
				break
			}
		}
		if _, _, err := decodeSplitDynamoDBAIAgentClientSnapshot(items); !errors.Is(err, errAIAgentSnapshotConflict) {
			t.Fatalf("corrupt chunk was not rejected: %v", err)
		}
	}
}

func TestReplayWindowChangesStorageFormat(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	for i, count := range []int{130, 200, 200, 1} {
		s := replayWindowFixture(t, count)
		s.ExpectedVersion, s.Version = int64(i), int64(i+1)
		if err := f.store.SaveAIAgentClientSnapshot(t.Context(), s); err != nil {
			t.Fatalf("save version %d: %v", s.Version, err)
		}
		got, ok, err := f.store.LoadAIAgentClientSnapshot(t.Context())
		if err != nil || !ok || !reflect.DeepEqual(got.Events, s.Events) {
			t.Fatalf("reload version %d: found=%t err=%v", s.Version, ok, err)
		}
	}
}

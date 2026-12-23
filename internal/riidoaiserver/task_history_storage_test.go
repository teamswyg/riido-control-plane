package riidoaiserver

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestHistoryWritesOnlyChangedTask(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	snapshot := conversationSnapshotForTest(120)
	snapshot.TaskThreads["second"] = []AIAgentTaskThreadRecord{{TaskID: "second", ThreadID: "second-thread", ConversationID: "comment:other", AssignmentID: "second-run"}}
	snapshot.TaskThreadMessages["second-thread"] = []AIAgentTaskThreadHistoryMessage{{MessageID: "test", Body: "old"}}
	save := func() int {
		t.Helper()
		if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
			t.Fatal(err)
		}
		puts := 0
		for len(f.requests) > 0 {
			if (<-f.requests).header.Get("X-Amz-Target") == dynamoDBPutItemTarget {
				puts++
			}
		}
		return puts
	}
	before := save()
	snapshot.ExpectedVersion = snapshot.Version
	snapshot.Version++
	snapshot.TaskThreadMessages["second-thread"][0].Body = "new"
	after := save()
	if after != 1 || before <= after {
		t.Fatalf("chunk writes before=%d after=%d", before, after)
	}
	got, found, err := f.store.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !found || !reflect.DeepEqual(got.TaskThreadMessages, snapshot.TaskThreadMessages) {
		t.Fatalf("unreadable history: %v", err)
	}
	raw, _ := json.Marshal(got.TaskThreadMessages)
	expected, _ := json.Marshal(snapshot.TaskThreadMessages)
	if sha256Hex(raw) != sha256Hex(expected) {
		t.Fatal("changed canonical snapshot identity")
	}
}

package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

func TestTaskReadIndexChecksCommitAndIsolatesRows(t *testing.T) {
	s := snapshotTestRecord(time.Now().UTC())
	s.TaskThreads = map[string][]AIAgentTaskThreadRecord{"a": {{TaskID: "a", ThreadID: "x"}}, "b": {{TaskID: "b", ThreadID: "y"}}}
	s.TaskThreadMessages = map[string][]AIAgentTaskThreadHistoryMessage{"x": {{Body: "one"}}, "y": {{Body: "two"}}}
	var index taskReadIndex
	items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	load := func(id string, expectedHits int) (AIAgentClientSnapshot, error) {
		r := &taskReadRequest{task: id, index: &index, hits: map[string]*taskPartIndex{}}
		for _, item := range items {
			r.hit(item)
		}
		if len(r.hits) != expectedHits {
			t.Fatalf("hits=%d want=%d", len(r.hits), expectedHits)
		}
		ctx := context.WithValue(t.Context(), taskReadKey{}, r)
		snap, _, err := decodeAgentReadProjection(ctx, items, agentReadParts(agentReadHistory), nil)
		return snap, err
	}
	check := func(task, thread, body string, hits int) {
		t.Helper()
		snap, e := load(task, hits)
		if e != nil || len(snap.TaskThreads) != 1 || len(snap.TaskThreadMessages) != 1 || snap.TaskThreads[task][0].ThreadID != thread || snap.TaskThreadMessages[thread][0].Body != body {
			t.Fatalf("incorrect scoped history: %v", e)
		}
		snap.TaskThreads[task][0].ThreadID = "changed"
		snap.TaskThreadMessages[thread][0].Body = "changed"
	}
	check("a", "x", "one", 0)
	check("b", "y", "two", 2)
	check("a", "x", "one", 2)
	s.TaskThreadMessages["x"][0].Body = "updated"
	items, _, _, err = encodeSplitDynamoDBAIAgentClientSnapshot(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	check("a", "x", "updated", 1)
	item := dynamoDBAIAgentClientSnapshotItemsByPart(items)[dynamoDBAIAgentClientSnapshotPartTaskThreads]
	item["chunk_hashes_json"]["S"] = "invalid"
	if _, err := load("a", 1); err == nil {
		t.Fatal("accepted modified payload")
	}
}

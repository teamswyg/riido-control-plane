package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRosterCacheIsolatesViewsAndChecksEveryRead(t *testing.T) {
	var cache rosterThreadCache
	now := time.Now().UTC()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{TaskID: "task", AssignmentID: "first", AssignmentState: AgentAssignmentStateRunning, AgentSnapshot: &AIAgentTaskThreadAgentSnapshot{Name: "original"}, Lines: []AgentThreadProgressLine{{Message: "working"}}}}
	encode := func() []map[string]map[string]string {
		items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, nil)
		if err != nil {
			t.Fatal(err)
		}
		return items
	}
	items := encode()
	parts := agentReadParts(agentReadBootstrap)
	load := func() *DevelopmentAIAgentClientStore {
		s, _, err := decodeAgentReadProjection(t.Context(), items, parts, &cache)
		if err != nil {
			t.Fatal(err)
		}
		v := NewDevelopmentAIAgentClientStore()
		if err := v.restoreAgentReadSnapshot(s, agentReadBootstrap); err != nil {
			t.Fatal(err)
		}
		return v
	}
	first := load().taskThreads["task"]
	cached := &cache.threads["task"][0]
	first[0].AgentSnapshot.Name = "changed"
	first[0].Lines[0].Message = "changed"
	second := load().taskThreads["task"]
	if cached != &cache.threads["task"][0] || second[0].AgentSnapshot.Name != "original" || second[0].Lines[0].Message != "working" {
		t.Fatal("cache miss or mutation leaked")
	}
	item := dynamoDBAIAgentClientSnapshotItemsByPart(items)[dynamoDBAIAgentClientSnapshotPartTaskThreads]
	item["part_gzip"]["S"] = "bad"
	if _, _, err := decodeAgentReadProjection(t.Context(), items, parts, &cache); err == nil {
		t.Fatal("cache served corrupt part")
	}
	snapshot.TaskThreads["task"][0].AssignmentID = "second"
	items = encode()
	if load().taskThreads["task"][0].AssignmentID != "second" {
		t.Fatal("stale assignment")
	}
	cache.gate.Lock()
	defer cache.gate.Unlock()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := cache.read(ctx, cache.hash, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cache wait: %v", err)
	}
}

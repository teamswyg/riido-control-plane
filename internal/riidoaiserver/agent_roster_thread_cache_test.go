package riidoaiserver

import (
	"context"
	"fmt"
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
	if _, err := cache.read(ctx, cache.hash, nil); err != context.Canceled {
		t.Fatalf("cache wait: %v", err)
	}
}

func BenchmarkAgentRosterProjection(b *testing.B) {
	now := time.Now().UTC()
	s := snapshotTestRecord(now)
	for i := range 400 {
		id := fmt.Sprint(i)
		thread := AIAgentTaskThreadRecord{TaskID: id, ThreadID: id, AgentID: "agent-a", AssignmentID: id, AssignmentState: AgentAssignmentStateCompleted, StartedAt: now}
		for j := range 35 {
			thread.Lines = append(thread.Lines, AgentThreadProgressLine{Seq: j, Message: "finished work", ObservedAt: now})
		}
		s.TaskThreads[id] = []AIAgentTaskThreadRecord{thread}
	}
	items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(s, nil)
	if err != nil {
		b.Fatal(err)
	}
	parts := agentReadParts(agentReadBootstrap)
	for _, name := range []string{"uncached", "reused"} {
		b.Run(name, func(b *testing.B) {
			var cache *rosterThreadCache
			if name == "reused" {
				cache = &rosterThreadCache{}
			}
			read := func() {
				v, _, err := decodeAgentReadProjection(b.Context(), items, parts, cache)
				if err != nil {
					b.Fatal(err)
				}
				if err := NewDevelopmentAIAgentClientStore().restoreAgentReadSnapshot(v, agentReadBootstrap); err != nil {
					b.Fatal(err)
				}
			}
			read()
			b.ReportAllocs()
			for b.Loop() {
				read()
			}
		})
	}
}

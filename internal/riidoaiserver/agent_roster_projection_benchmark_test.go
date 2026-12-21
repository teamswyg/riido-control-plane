package riidoaiserver

import (
	"fmt"
	"testing"
	"time"
)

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

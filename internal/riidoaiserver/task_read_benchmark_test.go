package riidoaiserver

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func BenchmarkIndexedTaskRead(b *testing.B) {
	for _, n := range []int{1, 100, 400} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			now := time.Now().UTC()
			s := snapshotTestRecord(now)
			for i := range n {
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
			parts := agentReadParts(agentReadHistory)
			var index taskReadIndex
			for b.Loop() {
				read := &taskReadRequest{task: "0", index: &index, hits: map[string]*taskPartIndex{}}
				for _, item := range items {
					read.hit(item)
				}
				ctx := context.WithValue(b.Context(), taskReadKey{}, read)
				snapshot, _, err := decodeAgentReadProjection(ctx, items, parts, nil)
				if err != nil {
					b.Fatal(err)
				}
				view := NewDevelopmentAIAgentClientStore()
				if err := view.restoreAgentReadSnapshot(snapshot, agentReadHistory); err != nil {
					b.Fatal(err)
				}
				r, err := view.ListAIAgentTaskThreadHistory(b.Context(), AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}, "0")
				if err != nil || len(r.Threads) != 1 {
					b.Fatalf("wanted single task: %d err=%v", len(r.Threads), err)
				}
			}
		})
	}
}

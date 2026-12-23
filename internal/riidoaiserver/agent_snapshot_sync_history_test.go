package riidoaiserver

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func syncHistoryFixture(n int) (AIAgentClientSnapshot, AuthorizationResult) {
	snap := snapshotTestRecord(time.Now().UTC())
	snap.TaskAgentMemberships = map[string]map[string]AIAgentTaskMembership{}
	for i := range n {
		id := fmt.Sprintf("thread-%d", i)
		row := AIAgentTaskThreadRecord{ThreadID: id, TaskID: id, AgentID: "agent-a", AssignmentID: id, AssignmentState: AgentAssignmentStateCompleted, Message: "Saved result."}
		for j := range 35 {
			row.Lines = append(row.Lines, AgentThreadProgressLine{Seq: j + 1, Message: "검토한 변경 [details](https://example.org/code) 내용과 실행 결과를 확인했습니다."})
		}
		snap.TaskThreads[id] = []AIAgentTaskThreadRecord{row}
	}
	return snap, AuthorizationResult{WorkspaceID: snap.WorkspaceID, PrincipalID: "user-1"}
}

func TestCommittedSyncOnlyReusesSameStreamVerifiedHistory(t *testing.T) {
	snapshot, principal := syncHistoryFixture(2)
	first := NewDevelopmentAIAgentClientStore()
	if err := first.restoreAgentReadSnapshot(snapshot, agentReadSync); err != nil {
		t.Fatal(err)
	}
	before, err := first.snapshotSyncCursors(t.Context(), principal)
	if err != nil {
		t.Fatal(err)
	}
	key := streamHistoryKey{"ws", "a", "m", "t", "b"}
	snapshot.Devices[0].DaemonLastSeenAt = time.Now().UTC().Add(time.Minute)
	for i, other := range []streamHistoryKey{key, {"ws", "a", "m", "t", "changed"}, {"ws", "blocked", "m", "t", "b"}, {"ws", "a", "new", "t", "b"}, {"ws", "a", "m", "result", "b"}, {"new", "a", "m", "t", "b"}, {}} {
		read := &streamRead{previous: first, last: key, current: other}
		view := NewDevelopmentAIAgentClientStore()
		if err := restoreStreamView(context.WithValue(t.Context(), streamReadKey{}, read), view, snapshot, agentReadSync); err != nil {
			t.Fatal(err)
		}
		if read.reused != (i == 0) {
			t.Fatalf("unexpected history reuse for key %d", i)
		}
		if !view.devices[0].DaemonLastSeenAt.Equal(snapshot.Devices[0].DaemonLastSeenAt) {
			t.Fatal("stale device")
		}
		got, err := view.snapshotSyncCursors(t.Context(), principal)
		if err != nil || got.Threads != before.Threads {
			t.Fatal("changed cursor for unchanged history", err)
		}
	}
}

func BenchmarkStreamDeviceChange(b *testing.B) {
	snapshot, principal := syncHistoryFixture(1600)
	for _, reuse := range []bool{false, true} {
		b.Run(fmt.Sprintf("reuse_%t", reuse), func(b *testing.B) {
			old := NewDevelopmentAIAgentClientStore()
			if err := old.restoreAgentReadSnapshot(snapshot, agentReadSync); err != nil {
				b.Fatal(err)
			}
			before, err := old.snapshotSyncCursors(b.Context(), principal)
			if err != nil {
				b.Fatal(err)
			}
			read := &streamRead{previous: old, last: streamHistoryKey{"ws", "a", "m", "t", "b"}}
			var cursor string
			if reuse {
				read.current = read.last
				cursor = before.Threads
			}
			ctx := context.WithValue(b.Context(), streamReadKey{}, read)
			b.ResetTimer()
			for range b.N {
				view := NewDevelopmentAIAgentClientStore()
				if err := restoreStreamView(ctx, view, snapshot, agentReadSync); err != nil {
					b.Fatal(err)
				}
				got, err := view.syncCursors(ctx, principal, cursor)
				if err != nil || got.Threads != before.Threads {
					b.Fatal("cursor mismatch", err)
				}
			}
		})
	}
}

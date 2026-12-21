package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func BenchmarkAgentRosterSnapshot(b *testing.B) {
	now := time.Now().UTC()
	source := snapshotTestRecord(now)
	for i := range 400 {
		id := fmt.Sprint(i)
		thread := AIAgentTaskThreadRecord{ThreadID: id, TaskID: id, AgentID: "agent-a", AssignmentID: id, AssignmentState: AgentAssignmentStateCompleted, StartedAt: now}
		for j := range 35 {
			text := "작업 상태를 확인했습니다"
			if j%4 == 0 {
				text = "Updated [report](/Users/example/project/report.md) and ran tests."
			}
			thread.Lines = append(thread.Lines, AgentThreadProgressLine{Seq: j, Message: text, ObservedAt: now})
		}
		source.TaskThreads[id] = []AIAgentTaskThreadRecord{thread}
	}
	raw, err := json.Marshal(source.TaskThreads)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		snapshot := snapshotTestRecord(now)
		if err := json.Unmarshal(raw, &snapshot.TaskThreads); err != nil {
			b.Fatal(err)
		}
		view := NewDevelopmentAIAgentClientStore()
		if err := view.restoreAgentReadSnapshot(snapshot, agentReadBootstrap); err != nil {
			b.Fatal(err)
		}
		if _, err := view.BootstrapAIAgentClient(b.Context(), AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}, ClientKindWeb); err != nil {
			b.Fatal(err)
		}
	}
}

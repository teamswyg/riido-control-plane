package riidoaiserver

import (
	"testing"
	"time"
)

func TestCommittedSyncIgnoresProgressAndHeartbeatTimestampChurn(t *testing.T) {
	now := time.Now().UTC()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{ThreadID: "thread", TaskID: "task", AgentID: "agent-a", AssignmentID: "assignment", WorkStatus: AgentWorkStatusRunning, AssignmentState: AgentAssignmentStateRunning, StartedAt: now}}
	view := NewDevelopmentAIAgentClientStore()
	if err := view.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: snapshot.WorkspaceID}
	before, err := view.snapshotSyncCursors(t.Context(), principal)
	if err != nil {
		t.Fatal(err)
	}
	view.mu.Lock()
	view.taskThreads["task"][0].Lines = []AgentThreadProgressLine{{Seq: 1, Message: "preview"}}
	view.devices[0].DaemonLastSeenAt = now.Add(time.Second)
	view.mu.Unlock()
	after, err := view.snapshotSyncCursors(t.Context(), principal)
	if err != nil || before != after {
		t.Fatalf("unchanged semantic state forced refresh: err=%v", err)
	}
	view.mu.Lock()
	view.taskThreads["task"][0].AssignmentState = AgentAssignmentStateCompleted
	view.taskThreads["task"][0].WorkStatus = AgentWorkStatusCompleted
	view.taskThreads["task"][0].ResultMessage = "committed result"
	view.mu.Unlock()
	after, err = view.snapshotSyncCursors(t.Context(), principal)
	if err != nil || before.Threads == after.Threads {
		t.Fatal("terminal state did not change cursor")
	}
}

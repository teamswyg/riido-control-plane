package riidoaiserver

import "testing"

func TestCLIAgentStartChecksAllCurrentRuns(t *testing.T) {
	in := cliAgentExecution{TaskID: "task", AgentID: "agent", Action: "agent-start"}
	parent := AIAgentTaskThreadHistoryRecord{ThreadID: "old", TaskID: in.TaskID, AgentID: in.AgentID, AssignmentState: AgentAssignmentStateWaiting}
	next := AIAgentTaskThreadHistoryRecord{ThreadID: "new", ParentThreadID: parent.ThreadID, TaskID: in.TaskID, AgentID: in.AgentID, AssignmentState: AgentAssignmentStateCompleted}
	check := func(allowed bool, rows ...AIAgentTaskThreadHistoryRecord) {
		t.Helper()
		err := in.checkThread("owner", AIAgentTaskThreadHistoryCollectionResponse{TaskID: in.TaskID, Threads: rows})
		if (err == nil) != allowed {
			t.Fatalf("start allowed=%v, want %v", err == nil, allowed)
		}
	}
	check(false, parent)
	check(true, next, parent)
	check(true, parent, next)
	other := next
	other.AgentID = "peer"
	check(false, parent, other)
	other = next
	other.TaskID = "other"
	check(false, other, parent)
	for _, state := range []AgentAssignmentState{AgentAssignmentStateRunning, AgentAssignmentStateQueued, AgentAssignmentStateWaiting, AgentAssignmentStateStopping} {
		next.AssignmentState = state
		check(false, parent, next)
		check(false, next, parent)
	}
}

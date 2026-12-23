package riidoaiserver

import (
	"testing"
	"time"
)

func TestAgentStatusBatch(t *testing.T) {
	s := NewDevelopmentAIAgentClientStore()
	s.agents = map[string]AgentClientRecord{
		"active": {AgentID: "active", WorkStatus: AgentWorkStatusIdle},
		"stale":  {AgentID: "stale", WorkStatus: AgentWorkStatusRunning},
		"done":   {AgentID: "done", WorkStatus: AgentWorkStatusCompleted},
	}
	start := time.Unix(100, 0)
	s.taskThreads = map[string][]AIAgentTaskThreadRecord{
		"first": {
			{AgentID: "active", ThreadID: "a", StartedAt: start, AssignmentState: AgentAssignmentStateRunning},
			{AgentID: "stale", ThreadID: "x", StartedAt: start, AssignmentState: AgentAssignmentStateCompleted},
		},
		"second": {
			{AgentID: "active", ThreadID: "b", StartedAt: start, AssignmentState: AgentAssignmentStateQueued},
			{AgentID: "active", ThreadID: "c", StartedAt: start.Add(-time.Second), AssignmentState: AgentAssignmentStateRunning},
			{AgentID: "active", ThreadID: "d", StartedAt: start.Add(time.Second), AssignmentState: AgentAssignmentStateCompleted},
		},
	}
	s.reprojectAgentsFromTaskThreadsLocked()
	for id, want := range map[string]AgentWorkStatus{"active": AgentWorkStatusQueued, "stale": AgentWorkStatusIdle, "done": AgentWorkStatusCompleted} {
		got := s.agents[id]
		n := 0
		if id == "active" {
			n = 3
		}
		if got.WorkStatus != want || got.AssignedTaskCount != n || got.Editability != editabilityForAssignedTasks(n) {
			t.Fatalf("%s: status %v count %d", id, got.WorkStatus, got.AssignedTaskCount)
		}
		if single := s.projectAgentWorkStatusFromThreadsLocked(got); single.WorkStatus != got.WorkStatus || single.AssignedTaskCount != n {
			t.Fatalf("%s: mismatch between single and batch", id)
		}
	}
}

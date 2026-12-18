package riidoaiserver

import (
	"testing"
	"time"
)

// RIID-9351: agent IDs are derived from owner and runtime, so an agent created
// after deleting another for the same runtime reuses the ID. Runs recorded
// before this agent existed belong to the deleted one and must not appear.
func TestAgentDashboardExcludesRunsBeforeAgentCreation(t *testing.T) {
	created := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	before, after := created.Add(-time.Hour), created.Add(time.Minute)
	history := AgentDashboardHistory{Runs: []AgentDashboardRun{
		{Assignment: Assignment{ID: "deleted-agent-run", TaskID: "task", State: AssignmentCompleted, CreatedAt: before}, EndedAt: &before},
		{Assignment: Assignment{ID: "deleted-agent-queue", TaskID: "task", State: AssignmentQueued, CreatedAt: before}, QueuePosition: 1},
		{Assignment: Assignment{ID: "own-run", TaskID: "task", State: AssignmentCompleted, CreatedAt: after}, EndedAt: &after},
	}}
	tasks := map[string]AIAgentTaskContextComponent{"task": {ID: "task", Title: "Visible"}}

	view := buildAgentDashboard(AgentClientRecord{AgentID: "agent-a", CreatedAt: created}, history, tasks, 1, after)
	if view.Total != 1 || len(view.History) != 1 || view.History[0].AssignmentID != "own-run" {
		t.Fatalf("history includes runs from before creation: %+v", view.History)
	}
	if len(view.Queue) != 0 || view.WaitingCount != 0 || view.CompletedRuns != 1 {
		t.Fatalf("queue/count includes runs from before creation: %+v", view)
	}

	fresh := buildAgentDashboard(AgentClientRecord{AgentID: "agent-a", CreatedAt: after.Add(time.Minute)}, history, tasks, 1, after)
	if fresh.Total != 0 || len(fresh.History) != 0 || fresh.CompletedRuns != 0 {
		t.Fatalf("new agent shows prior history: %+v", fresh)
	}

	legacy := buildAgentDashboard(AgentClientRecord{AgentID: "agent-a"}, history, tasks, 1, after)
	if legacy.Total != 2 {
		t.Fatalf("agents without a creation time keep their history: %+v", legacy.History)
	}
}

package riidoaiserver

import (
	"context"
	"strings"
	"testing"
	"time"
)

type scopedDashboardStore struct{ records []AssignmentOperationRecord }

func (*scopedDashboardStore) SaveAssignmentOperation(context.Context, AssignmentOperationRecord) error {
	return nil
}
func (*scopedDashboardStore) Close() error { return nil }
func (*scopedDashboardStore) LoadAssignmentOperations(context.Context) ([]AssignmentOperationRecord, error) {
	panic("dashboard must not replay global journal")
}

func (s *scopedDashboardStore) LoadAgentAssignmentOperations(_ context.Context, id string) ([]AssignmentOperationRecord, error) {
	return s.records, nil
}

func TestAgentDashboardUsesScopedHistoryAndRetainsStartupHistory(t *testing.T) {
	now := time.Now().UTC()
	state := newStoreState()
	applyAssignmentToState(&state, Assignment{ID: "legacy", TaskID: "old", AgentID: "agent", State: AssignmentCompleted, CreatedAt: now, UpdatedAt: now})
	applyAssignmentToState(&state, Assignment{ID: "private", TaskID: "hidden", AgentID: "other", State: AssignmentCompleted, CreatedAt: now, UpdatedAt: now})
	record := replayOperationRecord("new", "fresh", "agent", AssignmentCompleted, 1, now)
	store := newStoreWithConfig(StoreConfig{OperationStore: &scopedDashboardStore{records: []AssignmentOperationRecord{record}}}, state)
	defer store.Close()
	history, err := store.LoadAgentDashboardHistory(context.Background(), "agent")
	if err != nil {
		t.Fatal(err)
	}
	if len(history.Runs) != 2 {
		t.Fatalf("startup or cross-replica history lost: %+v", history)
	}
	for _, run := range history.Runs {
		if run.Assignment.AgentID != "agent" {
			t.Fatal("foreign agent leaked")
		}
	}
}

func TestScopeAgentDashboardRunsKeepsCurrentIncarnationOfViewerWorkspace(t *testing.T) {
	createdAt := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	runs := []AgentDashboardRun{
		{Assignment: Assignment{ID: "deleted-incarnation", CreatedAt: createdAt.Add(-time.Hour)}},
		{Assignment: Assignment{ID: "deleted-undated-create", UpdatedAt: createdAt.Add(-time.Hour)}},
		{Assignment: Assignment{ID: "clock-skew", CreatedAt: createdAt.Add(-time.Second)}},
		{Assignment: Assignment{ID: "current", WorkspaceID: "workspace-a", CreatedAt: createdAt.Add(time.Minute)}},
		{Assignment: Assignment{ID: "undated"}},
		{Assignment: Assignment{ID: "foreign", WorkspaceID: "workspace-b", CreatedAt: createdAt.Add(time.Hour)}},
	}
	ids := func(agentCreatedAt time.Time) string {
		out := []string{}
		for _, run := range scopeAgentDashboardRuns(runs, "workspace-a", agentCreatedAt) {
			out = append(out, run.Assignment.ID)
		}
		return strings.Join(out, ",")
	}
	if got := ids(createdAt); got != "clock-skew,current,undated" {
		t.Fatalf("scoped runs=%s", got)
	}
	if got := ids(time.Time{}); got != "deleted-incarnation,deleted-undated-create,clock-skew,current,undated" {
		t.Fatalf("runs without agent created_at=%s", got)
	}
}

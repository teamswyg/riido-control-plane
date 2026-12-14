package riidoaiserver

import (
	"context"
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

func TestDashboardRunVisibleForAgentHidesRunsOfDeletedAgentWithSameID(t *testing.T) {
	createdAt := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		name       string
		assignment Assignment
		want       bool
	}{
		{"deleted agent run", Assignment{CreatedAt: createdAt.Add(-time.Hour)}, false},
		{"deleted agent run without created_at", Assignment{UpdatedAt: createdAt.Add(-time.Hour)}, false},
		{"clock skew", Assignment{CreatedAt: createdAt.Add(-time.Second)}, true},
		{"current run", Assignment{WorkspaceID: "workspace-a", CreatedAt: createdAt.Add(time.Minute)}, true},
		{"undated run", Assignment{}, true},
		{"foreign workspace", Assignment{WorkspaceID: "workspace-b", CreatedAt: createdAt.Add(time.Hour)}, false},
	}
	for _, tc := range cases {
		if got := dashboardRunVisibleForAgent(tc.assignment, "workspace-a", createdAt); got != tc.want {
			t.Errorf("%s: visible=%v, want %v", tc.name, got, tc.want)
		}
	}
	if !dashboardRunVisibleForAgent(Assignment{CreatedAt: createdAt.Add(-time.Hour)}, "workspace-a", time.Time{}) {
		t.Error("agent without created_at must keep every run")
	}
}

package riidoaiserver

import (
	"testing"
	"time"
)

func TestDashboardCancellationOverridesOldWaitingSignal(t *testing.T) {
	history := AgentDashboardHistory{Runs: []AgentDashboardRun{{Assignment: Assignment{ID: "a", TaskID: "task", State: AssignmentCancelling}, Waiting: true}}}
	view := buildAgentDashboard(AgentClientRecord{}, history, map[string]AIAgentTaskContextComponent{"task": {ID: "task"}}, 1, time.Now())
	if view.Current == nil || view.Current.State != "cancelling" || view.ConfirmationCount != 0 {
		t.Fatalf("pending stop lost: %+v", view.Current)
	}
}

func TestDashboardExcludesExpiredStopFromActiveCount(t *testing.T) {
	now := time.Now().UTC()
	db := &runtimeFakeActiveLeaseOperationStore{activeFound: true, activeLease: AssignmentActiveLease{AgentID: "agent", ActiveAssignmentID: "stop", LeaseExpiresAt: now.Add(time.Second)}}
	state := newStoreState()
	applyAssignmentToState(&state, Assignment{ID: "stop", AgentID: "agent", TaskID: "task", State: AssignmentCancelling, CreatedAt: now.Add(-time.Hour), UpdatedAt: now})
	s := newStoreWithConfig(StoreConfig{Now: func() time.Time { return now }, OperationStore: db}, state)
	defer s.Close()
	read := func() AgentDashboardResponse {
		h, err := s.LoadAgentDashboardHistory(t.Context(), "agent")
		if err != nil {
			t.Fatal(err)
		}
		return buildAgentDashboard(AgentClientRecord{AgentID: "agent"}, h, map[string]AIAgentTaskContextComponent{"task": {ID: "task"}}, 1, now)
	}
	if v := read(); v.Current == nil || len(v.History) != 0 {
		t.Fatal("lost current cancellation")
	}
	now = now.Add(time.Second)
	if v := read(); v.Current != nil || len(v.History) != 1 || v.History[0].State != "cancelling" || v.History[0].EndedAt != nil || v.CompletedRuns != 0 {
		t.Fatalf("expired stop not preserved separately: current=%v history=%v", v.Current, v.History)
	}
}

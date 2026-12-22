package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

func TestPollClaimsNextAfterRemoteTerminal(t *testing.T) {
	for _, local := range []AssignmentState{AssignmentRunning, AssignmentCancelling} {
		now := time.Now()
		a := Assignment{ID: "previous", TaskID: "task1", AgentID: "agent", State: local, CreatedAt: now.Add(-time.Minute), UpdatedAt: now}
		durable := a
		durable.State = AssignmentFailed
		ops := &terminalLeaseOperations{conditionalTestOperations: conditionalTestOperations{projection: AssignmentProjection{Assignment: durable, LastEventSeq: 20}}}
		s := NewStoreWithConfig(StoreConfig{OperationStore: ops, ActiveLeaseDuration: 300 * time.Second})
		defer s.Close()
		state := newStoreState()
		applyAssignmentToState(&state, a)
		applyAssignmentToState(&state, Assignment{ID: "next", TaskID: "task2", AgentID: "agent", State: AssignmentQueued, CreatedAt: now, UpdatedAt: now})
		resp, _, _, _, err := s.handlePoll(context.Background(), &state, "agent", PollRequest{}, true)
		if err != nil || resp.Action != PollStart || resp.Assignment.ID != "next" || state.assignments["previous"].State != AssignmentFailed {
			t.Fatalf("%s: action=%s err=%v", local, resp.Action, err)
		}
	}
}

type pendingQueueOperations struct{ terminalLeaseOperations }

func (*pendingQueueOperations) LoadAgentQueueAssignments(_ context.Context, id string) ([]Assignment, error) {
	if id == "waiting" {
		return []Assignment{{ID: "next", AgentID: id, State: AssignmentQueued}}, nil
	}
	return nil, nil
}

func TestAssignmentNotificationsRetryOnlyWaiting(t *testing.T) {
	now := time.Unix(1000, 0)
	s := NewStoreWithConfig(StoreConfig{OperationStore: &pendingQueueOperations{}, Now: func() time.Time { return now }})
	defer s.Close()
	versions := func() map[string]string {
		v, err := s.AssignmentSignalVersions(context.Background(), []string{"idle", "waiting"})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	initial := versions()
	now = now.Add(time.Second)
	if versions()["waiting"] != initial["waiting"] {
		t.Fatal("retry storm")
	}
	now = now.Add(10 * time.Second)
	next := versions()
	if initial["idle"] != next["idle"] || initial["waiting"] == next["waiting"] {
		t.Fatalf("unexpected retry: %v -> %v", initial, next)
	}
}

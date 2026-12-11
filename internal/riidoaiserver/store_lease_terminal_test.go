package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

type terminalLeaseOperations struct {
	conditionalTestOperations
	terminalOnSave bool
}

func (s *terminalLeaseOperations) LoadAgentActiveAssignment(context.Context, string) (AssignmentActiveLease, bool, error) {
	return AssignmentActiveLease{}, false, nil
}

func (s *terminalLeaseOperations) RefreshAgentActiveAssignment(context.Context, Assignment, time.Time) error {
	return nil
}

func (s *terminalLeaseOperations) SaveAssignmentOperation(ctx context.Context, r AssignmentOperationRecord) error {
	if s.terminalOnSave {
		s.terminalOnSave = false
		s.projection.Assignment.State = AssignmentFailed
		s.projection.LastEventSeq++
		return errAssignmentProjectionConflict
	}
	return s.conditionalTestOperations.SaveAssignmentOperation(ctx, r)
}

func TestLeaseRepairPreservesDurableTerminal(t *testing.T) {
	for _, terminal := range []AssignmentState{AssignmentFailed, AssignmentCompleted, AssignmentCancelled} {
		t.Run(string(terminal), func(t *testing.T) {
			now := time.Now()
			stale := Assignment{ID: "a", TaskID: "t", AgentID: "agent", State: AssignmentRunning, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Minute * 3)}
			durable := stale
			durable.State = terminal
			ops := &terminalLeaseOperations{conditionalTestOperations: conditionalTestOperations{projection: AssignmentProjection{Assignment: durable, LastEventSeq: 20}}}
			store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
			defer store.Close()
			state := newStoreState()
			applyAssignmentToState(&state, stale)
			got, saved, err := store.repairExpiredAssignment(&state, stale, "active assignment lease expired", nil)
			if err != nil || !saved || got.State != terminal || len(ops.records) != 0 || state.nextEventSeq != 20 {
				t.Fatalf("got=%+v saved=%v err=%v records=%d seq=%d", got, saved, err, len(ops.records), state.nextEventSeq)
			}
		})
	}
}

func TestLeaseRepairLosesRaceToProviderTerminal(t *testing.T) {
	now := time.Now()
	a := Assignment{ID: "a", TaskID: "t", AgentID: "agent", State: AssignmentRunning, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-time.Minute * 3)}
	ops := &terminalLeaseOperations{conditionalTestOperations: conditionalTestOperations{projection: AssignmentProjection{Assignment: a, LastEventSeq: 20}}, terminalOnSave: true}
	store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	defer store.Close()
	state := newStoreState()
	applyAssignmentToState(&state, a)
	got, _, err := store.repairExpiredAssignment(&state, a, "active assignment lease expired", nil)
	if err != nil || got.State != AssignmentFailed || len(ops.records) != 0 || state.nextEventSeq != 21 {
		t.Fatalf("got=%+v err=%v records=%d seq=%d", got, err, len(ops.records), state.nextEventSeq)
	}
}

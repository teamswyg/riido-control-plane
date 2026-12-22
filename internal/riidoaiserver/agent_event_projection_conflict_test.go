package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

func TestEventSaveConflictDeliversOnlyCommittedProjection(t *testing.T) {
	for _, tc := range []struct {
		name             string
		err              error
		failures, writes int
	}{
		{"fresh", nil, 0, 1},
		{"race", errTaskAgentSnapshotChanged, 1, 2},
		{"exhausted", ErrAIAgentMembershipChanged, 5, 3},
		{"cancelled", context.Canceled, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := NewDevelopmentAIAgentClientStore()
			now := time.Now().UTC()
			base.repairStaleActiveTaskThreads(now)
			_, events, cancel, err := base.SubscribeAIAgentClientEvents(t.Context(), AuthorizationResult{PrincipalID: "user-1"})
			if err != nil {
				t.Fatal(err)
			}
			defer cancel()
			snap, err := base.snapshot(now)
			if err != nil {
				t.Fatal(err)
			}
			db := &repairConflictStore{committed: snap, err: tc.err, failures: tc.failures}
			store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base, snapshotStore: db, snapshotReloadInterval: time.Hour, snapshotLastReloadAt: now, version: snap.Version}
			event := TaskEvent{TaskID: "event-save", AgentID: "agent-public-openclaw", AssignmentID: "event-save-assignment", State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"}
			err = store.RecordAIAgentAssignmentEvent(t.Context(), event.AgentID, AgentEventRequest{}, event)
			success := tc.writes > tc.failures
			if (err == nil) != success || db.writes != tc.writes {
				t.Fatalf("writes=%d err=%v", db.writes, err)
			}
			if !success && len(events) != 0 {
				t.Fatal("uncommitted event delivered")
			}
			if success && len(events) == 0 {
				t.Fatal("missing committed event")
			}
			if got := len(events); got != len(db.committed.Events)-len(snap.Events) {
				t.Fatalf("subscriber events=%d committed delta=%d", got, len(db.committed.Events)-len(snap.Events))
			}
		})
	}
}

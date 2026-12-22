package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestThreadHistorySaveConflictRevalidatesProjection(t *testing.T) {
	const task, agent = "repair-commit", "agent-public-openclaw"
	for _, tc := range []struct {
		name             string
		err              error
		failures, writes int
		success          bool
	}{
		{"stale", errTaskAgentSnapshotChanged, 1, 2, true},
		{"membership", ErrAIAgentMembershipChanged, 1, 2, true},
		{"persistent", errAIAgentSnapshotConflict, 10, 3, false},
		{"unavailable", errors.New("unavailable"), 1, 1, false},
		{"canceled", context.Canceled, 1, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := NewDevelopmentAIAgentClientStore()
			principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
			if _, err := base.AssignAIAgentTask(t.Context(), principal, task, AssignAIAgentTaskRequest{AgentID: agent, AssignmentID: "repair-assignment"}); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			base.taskThreads[task][0].StartedAt = now
			base.repairStaleActiveTaskThreads(now)
			_, events, cancel, err := base.SubscribeAIAgentClientEvents(t.Context(), principal)
			if err != nil {
				t.Fatal(err)
			}
			defer cancel()
			snap, err := base.snapshot(now)
			if err != nil {
				t.Fatal(err)
			}
			db := &repairConflictStore{committed: snap, err: tc.err, failures: tc.failures}
			store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base, snapshotStore: db, snapshotReloadInterval: time.Hour, snapshotLastReloadAt: time.Now(), version: snap.Version}
			calls := 0
			reader := historyProjectionReaderFunc(func(ctx context.Context, id string) (AssignmentProjection, bool, error) {
				calls++
				return AssignmentProjection{Assignment: Assignment{ID: id, TaskID: task, AgentID: agent, State: AssignmentCompleted}}, true, nil
			})
			changed, err := store.reconcileThreadHistoryProjections(t.Context(), principal, "", reader, nil)
			if (err == nil) != tc.success || changed != tc.success || db.writes != tc.writes || calls != tc.writes {
				t.Fatalf("changed=%v err=%v writes=%d calls=%d", changed, err, db.writes, calls)
			}
			if got := len(events); got != len(db.committed.Events)-len(snap.Events) {
				t.Fatalf("subscriber events=%d committed delta=%d", got, len(db.committed.Events)-len(snap.Events))
			}
			if err = store.reloadSnapshot(t.Context()); err != nil {
				t.Fatal(err)
			}
			if (base.taskThreads[task][0].AssignmentState == AgentAssignmentStateCompleted) != tc.success {
				t.Fatal("loaded uncommitted projection")
			}
		})
	}
}

package riidoaiserver

import (
	"context"
	"errors"
	"testing"
)

type pendingSaveFailure struct {
	AIAgentClientSnapshotStore
	fail bool
}

func (s *pendingSaveFailure) SaveAIAgentClientSnapshot(ctx context.Context, snapshot AIAgentClientSnapshot) error {
	for _, threads := range snapshot.TaskThreads {
		for _, th := range threads {
			if th.CommentInvocation != nil && th.CommentInvocation.Outcomes["target:agent-owned-codex"] == commentInvocationPending && s.fail {
				return errors.New("pending save unavailable")
			}
		}
	}
	return s.AIAgentClientSnapshotStore.SaveAIAgentClientSnapshot(ctx, snapshot)
}

func TestPendingHandoffIsNotAcknowledgedBeforeDurableSave(t *testing.T) {
	f := busyCommentFixture(t)
	failing := &pendingSaveFailure{AIAgentClientSnapshotStore: f.snapshots, fail: true}
	f.client.snapshotStore = failing
	body := mentionHTML("agent-owned-codex") + "Review the client change."
	for range 2 {
		if w := f.complete(t, body); w.Code != 503 {
			t.Fatalf("unsaved handoff acknowledged: %d", w.Code)
		}
	}
	failing.fail = false
	if w := f.complete(t, body); w.Code != 200 {
		t.Fatalf("recovery: %d", w.Code)
	}
	reopened := openPersistentAIAgentClientStoreForDelegateTest(t, f.snapshots)
	events, _, err := reopened.listPendingCommentInvocations(t.Context(), "", 32)
	if err != nil || len(events) != 1 {
		t.Fatalf("pending request lost: %d %v", len(events), err)
	}
}

package riidoaiserver

import (
	"strings"
	"sync"
	"testing"
)

func TestPendingCommentHandoffRestartsAndResumesExactlyOnce(t *testing.T) {
	f := pendingBusyCommentFixture(t)
	f.client = openPersistentAIAgentClientStoreForDelegateTest(t, f.snapshots)
	f.s.aiAgent = f.client
	if _, err := f.s.retryPendingCommentInvocations(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	if len(f.threads(t)) != 2 {
		t.Fatal("restart forked an active execution")
	}
	finishBusyCommentTarget(t, f)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			replica := f.s
			replica.taskAgentExecutionGate = newTaskAgentExecutionGates()
			if _, err := replica.retryPendingCommentInvocations(t.Context(), ""); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	rows := f.threads(t)
	if len(rows) != 3 {
		t.Fatalf("wanted one follow-up, got %d threads", len(rows))
	}
	child := rows[2]
	if child.ConversationID != "comment:root" || child.ParentThreadID != "busy-review" {
		t.Fatalf("moved conversation: %+v", child)
	}
	p, found, err := f.assignments.LoadAssignmentProjection(t.Context(), child.AssignmentID)
	if err != nil || !found || p.Assignment.ResumeSessionID != "same-native-review-session" {
		t.Fatalf("lost native continuity: %+v %v", p, err)
	}
	if !strings.Contains(p.Assignment.Prompt, strings.TrimSpace(humanCommentMentionInstructions)) || strings.Contains(p.Assignment.Prompt, "## Decide who should do the work") {
		t.Fatal("resumed comment lost member guidance or repeated the Agent directory")
	}
	if rows[0].CommentInvocation.Outcomes["target:agent-owned-codex"] != "accepted" {
		t.Fatal("pending outcome not finalized")
	}
	f.client = openPersistentAIAgentClientStoreForDelegateTest(t, f.snapshots)
	f.s.aiAgent = f.client
	if _, err := f.s.retryPendingCommentInvocations(t.Context(), ""); err != nil {
		t.Fatal(err)
	}
	if len(f.threads(t)) != 3 {
		t.Fatal("restart repeated accepted work")
	}
}

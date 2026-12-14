package riidoaiserver

import (
	"testing"
	"time"
)

func busyCommentFixture(t *testing.T) *commentCallFixture {
	t.Helper()
	f := newCommentCallFixture(t)
	// A different request already owns the target in this same conversation.
	f.client.taskThreads[f.source.TaskID] = append(f.client.taskThreads[f.source.TaskID], AIAgentTaskThreadRecord{
		TaskID: f.source.TaskID, ThreadID: "busy-review", AssignmentID: "dev-assignment-busy",
		AgentID: "agent-owned-codex", ConversationID: "comment:root", StartedAt: time.Now(),
		AssignmentState: AgentAssignmentStateRunning, WorkStatus: AgentWorkStatusRunning,
	})
	if err := f.client.saveSnapshot(t.Context()); err != nil {
		t.Fatal(err)
	}
	return f
}

func pendingBusyCommentFixture(t *testing.T) *commentCallFixture {
	t.Helper()
	f := busyCommentFixture(t)
	for range 2 {
		if w := f.complete(t, mentionHTML("agent-owned-codex")+"Review the additional client change."); w.Code != 200 {
			t.Fatalf("completion: %d %s", w.Code, w.Body.String())
		}
	}
	rows := f.threads(t)
	if len(rows) != 2 {
		t.Fatalf("busy handoff created a concurrent execution: %d", len(rows))
	}
	if got := rows[0].CommentInvocation.Outcomes["target:agent-owned-codex"]; got != "pending" {
		t.Fatalf("busy request was discarded: %q", got)
	}
	for _, m := range f.client.taskThreadMessages[f.source.ThreadID] {
		if m.Role == "system" {
			t.Fatalf("busy request became an error notice: %s", m.Body)
		}
	}
	return f
}

func TestBusyCommentHandoffIsPendingWithoutFailureNotice(t *testing.T) {
	pendingBusyCommentFixture(t)
}

func finishBusyCommentTarget(t *testing.T, f *commentCallFixture) {
	t.Helper()
	target := &f.client.taskThreads[f.source.TaskID][1]
	target.AssignmentState, target.WorkStatus = AgentAssignmentStateCompleted, AgentWorkStatusCompleted
	target.CompletedAt = time.Now()
	if err := f.client.saveSnapshot(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.s.assignment = &nativeResumeProjectionStore{Store: f.assignments.Store, found: true, projection: AssignmentProjection{Assignment: Assignment{
		ID: target.AssignmentID, TaskID: target.TaskID, AgentID: target.AgentID,
		WorkspaceID: f.evidence.WorkspaceID, CreatedBy: "user-1", State: AssignmentCompleted,
		RuntimeProvider: "codex", ModelID: f.client.agents[target.AgentID].ModelID, ProviderSessionID: "same-native-review-session",
	}}}
}

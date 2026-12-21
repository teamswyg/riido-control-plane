package riidoaiserver

import (
	"testing"
	"time"
)

func commentThreadLinkFixture() (verifiedCommentDelivery, AssignAIAgentTaskRequest) {
	evidence := verifiedCommentDelivery{EventID: "event", CommentID: "reply", RootCommentID: "root", TaskID: "task", AgentID: "agent-owned-codex", WorkspaceID: defaultAIAgentClientWorkspaceID, PrincipalID: "user-1", Body: "review the result"}
	request := AssignAIAgentTaskRequest{AgentID: evidence.AgentID, RequestID: "comment:event", Instruction: evidence.Body, SourceCommentID: evidence.CommentID, conversationID: "comment:root", parentThreadID: "thread-parent", commentInvocation: newCommentInvocation(evidence)}
	return evidence, request
}

func recordRunningEventThread(t *testing.T, store *DevelopmentAIAgentClientStore, taskID, agentID, assignmentID string) AIAgentTaskThreadRecord {
	t.Helper()
	err := store.RecordAIAgentAssignmentEvent(t.Context(), agentID, AgentEventRequest{}, TaskEvent{TaskID: taskID, AgentID: agentID, AssignmentID: assignmentID, State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"})
	if err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	thread, ok := store.taskThreadForAssignmentLocked(taskID, agentID, assignmentID)
	if !ok {
		t.Fatalf("runtime event created no thread for %s", assignmentID)
	}
	return thread
}

func TestCommentThreadLinkPlacesEarlyRuntimeEventInComment(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	if err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-linked", request); err != nil {
		t.Fatal(err)
	}
	thread := recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, "asn-linked")
	if thread.ConversationID != "comment:root" || thread.SourceCommentID != "reply" || thread.SourceMessageID != "reply" ||
		thread.ParentThreadID != "thread-parent" || thread.CommentInvocation == nil {
		t.Fatalf("early runtime event left its comment: %+v", thread)
	}
}

func TestCommentThreadLinkReleaseAndScope(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	for _, id := range []string{"asn-released", "asn-other-agent"} {
		if err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, id, request); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.ReleaseCommentThreadLink(t.Context(), "asn-released"); err != nil {
		t.Fatal(err)
	}
	if thread := recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, "asn-released"); thread.SourceCommentID != "" {
		t.Fatalf("released link still placed the execution: %+v", thread)
	}
	if thread := recordRunningEventThread(t, store, evidence.TaskID, "agent-public-openclaw", "asn-other-agent"); thread.SourceCommentID != "" {
		t.Fatalf("link crossed to another agent's execution: %+v", thread)
	}
}

func TestCommentThreadLinkSkipsUnlinkableRequestsAndPrunesStaleLinks(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	unlinkable := request
	unlinkable.commentInvocation = nil
	if err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-plain", unlinkable); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	store.pendingCommentThreadLinks = map[string]pendingCommentThreadLink{"asn-stale": {TaskID: evidence.TaskID, AgentID: evidence.AgentID, RegisteredAt: time.Now().Add(-pendingCommentThreadLinkTTL - time.Minute)}}
	store.mu.Unlock()
	if err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-fresh", request); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.pendingCommentThreadLinks["asn-fresh"]; !ok || len(store.pendingCommentThreadLinks) != 1 {
		t.Fatalf("links after register: %+v", store.pendingCommentThreadLinks)
	}
}

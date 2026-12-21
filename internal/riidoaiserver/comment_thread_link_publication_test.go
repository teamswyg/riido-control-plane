package riidoaiserver

import (
	"context"
	"errors"
	"testing"
)

// A daemon may send /thread-progress before any status event; that path also
// creates the thread inside the registered comment.
func TestCommentThreadLinkPlacesProgressBatchThreadInComment(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	if err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-progress", request); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	store.appendThreadProgressLocked(AgentThreadProgressEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: "asn-progress", ThreadID: "thread-progress", RunID: "run-asn-progress", WorkStatus: AgentWorkStatusRunning, AssignmentState: AgentAssignmentStateRunning})
	thread, ok := store.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, "asn-progress")
	store.mu.Unlock()
	if !ok || thread.ConversationID != "comment:root" || thread.SourceCommentID != "reply" || thread.ParentThreadID != "thread-parent" {
		t.Fatalf("progress batch left the execution outside its comment: %+v", thread)
	}
}

// The publication finishes a linked thread without replacing the parent chosen
// first or a handoff outcome recorded after an early completion.
func TestCommentThreadLinkPublicationKeepsParentAndHandoff(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	request.AssignmentID = "asn-handoff"
	if err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, request.AssignmentID, request); err != nil {
		t.Fatal(err)
	}
	thread := recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, request.AssignmentID)
	thread.CommentInvocation.Outcomes = map[string]string{"agent-public-openclaw": "pending"}
	retry := request
	retry.parentThreadID = "thread-later-turn"
	store.mu.Lock()
	published := store.restoreRuntimeThreadCommentPublicationLocked(AuthorizationResult{PrincipalID: "user-1", WorkspaceID: evidence.WorkspaceID}, store.agents[evidence.AgentID], thread, retry)
	store.mu.Unlock()
	if published.ParentThreadID != "thread-parent" || published.CommentInvocation.Outcomes["agent-public-openclaw"] != "pending" {
		t.Fatalf("publication rewrote the linked thread: %+v", published)
	}
}

func TestCommentThreadLinkKeptWhenAssignOutcomeUnknown(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	server := NewServer(ServerConfig{AIAgentClient: store, CommentThreadEarlyLink: true})
	evidence, request := commentThreadLinkFixture()
	assign := AssignRequest{WorkspaceID: evidence.WorkspaceID, AgentID: evidence.AgentID, CreatedBy: "user-1", RequestID: request.RequestID}
	for _, tc := range []struct {
		err  error
		kept bool
	}{{context.DeadlineExceeded, true}, {errors.New("rejected"), false}} {
		id, err := server.registerCommentThreadLink(t.Context(), evidence.TaskID, assign, request)
		if err != nil || id == "" {
			t.Fatalf("register: %q %v", id, err)
		}
		server.releaseCommentThreadLinkAfterAssignFailure(t.Context(), id, tc.err)
		store.mu.Lock()
		_, kept := store.pendingCommentThreadLinks[id]
		store.mu.Unlock()
		if kept != tc.kept {
			t.Fatalf("assign error %v: link kept=%v, want %v", tc.err, kept, tc.kept)
		}
	}
}

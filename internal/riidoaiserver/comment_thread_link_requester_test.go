package riidoaiserver

import "testing"

// A reply to an early-linked run before its publication must not become the
// run's requester; the publication records the comment author.
func TestCommentThreadLinkReplyKeepsCommentAuthorAsRequester(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	request.AssignmentID = "asn-requester"
	if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, request.AssignmentID, request); err != nil {
		t.Fatal(err)
	}
	thread := recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, request.AssignmentID)
	store.mu.Lock()
	defer store.mu.Unlock()
	store.recordReplyRequesterLocked(evidence.TaskID, thread.ThreadID, "user-other")
	thread, _ = store.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, request.AssignmentID)
	published := store.restoreRuntimeThreadCommentPublicationLocked(AuthorizationResult{PrincipalID: "user-1", WorkspaceID: evidence.WorkspaceID}, store.agents[evidence.AgentID], thread, request)
	for _, row := range store.taskThreads[evidence.TaskID] {
		if row.ThreadID == published.ThreadID && row.RequestedBy != "user-1" {
			t.Fatalf("early-linked run attributed to %q, want the comment author", row.RequestedBy)
		}
	}
	store.taskThreads[evidence.TaskID] = append(store.taskThreads[evidence.TaskID], AIAgentTaskThreadRecord{TaskID: evidence.TaskID, ThreadID: "thread-plain", ConversationID: "comment:root", CommentInvocation: newCommentInvocation(evidence)})
	store.recordReplyRequesterLocked(evidence.TaskID, "thread-plain", "user-other")
	if row := store.taskThreads[evidence.TaskID][len(store.taskThreads[evidence.TaskID])-1]; row.RequestedBy != "user-other" {
		t.Fatalf("a reply to a published comment run without a requester did not record one: %+v", row)
	}
}

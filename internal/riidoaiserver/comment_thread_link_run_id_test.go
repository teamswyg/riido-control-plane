package riidoaiserver

import "testing"

// A daemon may report its own run ID in the first progress batch. The matching
// link still makes the publication finish the thread exactly once.
func TestCommentThreadLinkPublishesThreadWithDaemonRunID(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	request.AssignmentID = "asn-daemon-run"
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: evidence.WorkspaceID}
	if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, request.AssignmentID, request); err != nil {
		t.Fatal(err)
	}
	batch := AgentThreadProgressBatchRequest{AssignmentID: request.AssignmentID, TaskID: evidence.TaskID, RunID: "daemon-run-7", Lines: []AgentThreadProgressLine{{Seq: 1, Message: "reading"}}}
	if _, err := store.RecordAIAgentThreadProgress(t.Context(), evidence.AgentID, batch); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateAIAgentTaskAgentAssignment(t.Context(), principal, evidence.TaskID, request); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	thread, _ := store.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, request.AssignmentID)
	requests := 0
	for _, message := range store.taskThreadMessages[thread.ThreadID] {
		if message.Role == AIAgentTaskThreadMessageRoleUser && message.SourceMessageID == evidence.CommentID {
			requests++
		}
	}
	if thread.RunID != "daemon-run-7" || requests != 1 || len(store.pendingCommentThreadLinks) != 0 {
		t.Fatalf("publication skipped a linked thread with a daemon run: thread=%+v requests=%d links=%d", thread, requests, len(store.pendingCommentThreadLinks))
	}
}

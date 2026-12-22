package riidoaiserver

import "testing"

// The publication owes the requester's message exactly once, and leaves no
// pending link behind once it has committed, even after a process restart.
func assertCommentPublicationCompletedOnce(t *testing.T, client *PersistentAIAgentClientStore, thread AIAgentTaskThreadRecord, commentID string) {
	t.Helper()
	client.mu.Lock()
	defer client.mu.Unlock()
	requests := 0
	for _, message := range client.taskThreadMessages[thread.ThreadID] {
		if message.Role == AIAgentTaskThreadMessageRoleUser && message.SourceMessageID == commentID {
			requests++
		}
	}
	if requests != 1 {
		t.Fatalf("publication recorded the request comment %d times: %+v", requests, client.taskThreadMessages[thread.ThreadID])
	}
	if len(client.pendingCommentThreadLinks) != 0 {
		t.Fatalf("committed publication left pending comment links: %+v", client.pendingCommentThreadLinks)
	}
}

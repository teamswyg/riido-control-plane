package riidoaiserver

import "testing"

// A durable retry publishes the first thread without its history lookup, so
// it carries no parent. The registered link supplies the parent it agreed on.
func TestCommentThreadLinkRetryPublicationKeepsRegisteredParent(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	request.AssignmentID = "asn-retry-parent"
	if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, request.AssignmentID, request); err != nil {
		t.Fatal(err)
	}
	retry := request
	retry.parentThreadID = ""
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: evidence.WorkspaceID}
	if _, err := store.CreateAIAgentTaskAgentAssignment(t.Context(), principal, evidence.TaskID, retry); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	thread, ok := store.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, request.AssignmentID)
	if !ok || thread.ParentThreadID != "thread-parent" {
		t.Fatalf("retried publication dropped the registered parent: %+v", thread)
	}
}

// A parent chosen from a verified legacy conversation moves under the comment
// when an early runtime event consumes the link, as publication would move it.
func TestCommentThreadLinkEarlyThreadAdoptsLegacyParent(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	store.mu.Lock()
	store.taskThreads[evidence.TaskID] = append(store.taskThreads[evidence.TaskID], AIAgentTaskThreadRecord{TaskID: evidence.TaskID, AgentID: evidence.AgentID, ThreadID: "thread-parent", ConversationID: "thread-parent", SourceCommentID: "root"})
	store.mu.Unlock()
	request.legacyCommentConversations = []string{"thread-parent"}
	if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-legacy", request); err != nil {
		t.Fatal(err)
	}
	recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, "asn-legacy")
	store.mu.Lock()
	defer store.mu.Unlock()
	for _, row := range store.taskThreads[evidence.TaskID] {
		if row.ThreadID == "thread-parent" && row.ConversationID != "comment:root" {
			t.Fatalf("legacy parent stayed outside the comment conversation: %+v", row)
		}
	}
}

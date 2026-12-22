package riidoaiserver

import "testing"

// A duplicate delivery may register its link after the first delivery has
// published; replaying the receipt clears it instead of leaving it pending.
func TestCommentThreadLinkClearedWhenReceiptReplays(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: evidence.WorkspaceID}
	request.AssignmentID = "asn-duplicate"
	for range 2 {
		if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, request.AssignmentID, request); err != nil {
			t.Fatal(err)
		}
		if _, err := store.CreateAIAgentTaskAgentAssignment(t.Context(), principal, evidence.TaskID, request); err != nil {
			t.Fatal(err)
		}
		store.mu.Lock()
		pending := len(store.pendingCommentThreadLinks)
		store.mu.Unlock()
		if pending != 0 {
			t.Fatalf("published request left %d pending links", pending)
		}
	}
}

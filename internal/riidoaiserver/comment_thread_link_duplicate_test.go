package riidoaiserver

import "testing"

// Two replicas can deliver the same comment request and choose different
// parents. The first registered link wins, and the duplicate adopts its parent
// so the durable execution and the link agree on where the reply goes.
func TestCommentThreadLinkDuplicateDeliveryKeepsRegisteredParent(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	first, _ := newMembershipDynamoReplica(t, f)
	second, _ := newMembershipDynamoReplica(t, f)
	evidence, request := commentThreadLinkFixture()
	assign := AssignRequest{RequestID: request.RequestID, AgentID: evidence.AgentID}
	assignmentID := commentRequestAssignmentID(evidence.TaskID, assign)
	if _, _, err := first.RegisterCommentThreadLink(t.Context(), evidence.TaskID, assignmentID, request); err != nil {
		t.Fatal(err)
	}
	server := Server{aiAgent: second, config: ServerConfig{CommentThreadEarlyLink: true}}
	duplicate := request
	duplicate.parentThreadID = "thread-other"
	linkID, err := server.registerCommentThreadLink(t.Context(), evidence.TaskID, assign, &duplicate)
	if err != nil || linkID != assignmentID {
		t.Fatalf("duplicate registration = %q, %v", linkID, err)
	}
	if duplicate.parentThreadID != "thread-parent" {
		t.Fatalf("duplicate kept its own parent %q, want the registered parent", duplicate.parentThreadID)
	}
	if _, _, err := second.RegisterCommentThreadLink(t.Context(), evidence.TaskID, assignmentID, duplicate); err != nil {
		t.Fatal(err)
	}
	fresh, _ := newMembershipDynamoReplica(t, f)
	fresh.mu.Lock()
	defer fresh.mu.Unlock()
	if link := fresh.pendingCommentThreadLinks[assignmentID]; link.ParentThreadID != "thread-parent" {
		t.Fatalf("duplicate delivery replaced the registered parent: %+v", link)
	}
}

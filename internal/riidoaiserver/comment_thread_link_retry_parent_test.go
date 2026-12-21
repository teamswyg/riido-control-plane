package riidoaiserver

import "testing"

// Reply A completed before its publication; reply B then chose A as parent.
// A's retry keeps the parent A was registered with, so B cannot become A's
// parent and close a cycle.
func TestCommentThreadLinkRetryKeepsFirstParent(t *testing.T) {
	_, request := commentThreadLinkFixture()
	assign := AssignRequest{WorkspaceID: defaultAIAgentClientWorkspaceID, AgentID: request.AgentID, CreatedBy: "user-1", RequestID: request.RequestID}
	own := commentRequestAssignmentID("task", assign)
	rows := []AIAgentTaskThreadHistoryRecord{
		{TaskID: "task", ThreadID: "thread-a", AssignmentID: own, ConversationID: "comment:root", ParentThreadID: "thread-first"},
		{TaskID: "task", ThreadID: "thread-b", AssignmentID: "asn-b", ConversationID: "comment:root", ParentThreadID: "thread-a"},
	}
	publication := request
	publication.parentThreadID = ""
	if !reuseOwnCommentExecution(rows, "task", &publication, assign) || publication.parentThreadID != "thread-first" {
		t.Fatalf("retry chose a new parent: %q", publication.parentThreadID)
	}
	other := assign
	other.RequestID = "comment:other-event"
	if reuseOwnCommentExecution(rows, "task", &publication, other) {
		t.Fatal("another request reused this execution")
	}
}

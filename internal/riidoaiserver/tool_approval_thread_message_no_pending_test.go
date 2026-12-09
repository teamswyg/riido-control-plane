package riidoaiserver

import "testing"

func TestHTTPThreadMessageApprovalReplyWithoutPendingApprovalDoesNotCreateWork(t *testing.T) {
	for _, body := range []string{approvalChatBody, "승인해줘", "<p>승인해 주세요.</p>", "허용해줘"} {
		t.Run(body, func(t *testing.T) {
			assertHTTPThreadMessageApprovalReplyWithoutPendingDoesNotCreateWork(t, body)
		})
	}
}

func assertHTTPThreadMessageApprovalReplyWithoutPendingDoesNotCreateWork(t *testing.T, body string) {
	t.Helper()
	server := newApprovalChatTestServer(t)
	assigned := assignApprovalRoundTripTask(t, server)

	reply := postApprovalChatThreadMessage(t, server, assigned, body)

	if reply.AssignmentID != assigned.AssignmentID || reply.ThreadID != assigned.ThreadID {
		t.Fatalf("stale approval reply created new work: assigned=%+v reply=%+v", assigned, reply)
	}
	if reply.WorkStatus != AgentWorkStatusFailed ||
		reply.AssignmentState != AgentAssignmentStateFailed ||
		reply.CommentKind != AgentTaskCommentTaskFailed {
		t.Fatalf("stale approval reply state = %+v", reply)
	}
	if reply.Message != clientMessageToolApprovalUnavailable ||
		reply.ResultMessage != clientMessageToolApprovalUnavailable ||
		reply.ActiveStream != nil {
		t.Fatalf("stale approval reply response = %+v", reply)
	}
	assertApprovalChatHistoryMessage(t, server, assigned.ThreadID, body)
	assertApprovalChatHistoryBody(t, server, assigned.ThreadID, clientMessageToolApprovalUnavailable)
}

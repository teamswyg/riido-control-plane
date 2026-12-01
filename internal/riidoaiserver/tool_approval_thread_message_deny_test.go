package riidoaiserver

import "testing"

func TestHTTPThreadMessageDeniesPendingToolApproval(t *testing.T) {
	for _, body := range []string{"<p>거절합니다</p>", "DENY.", "<p>" + mentionHTML("agent-public-openclaw") + " reject</p>"} {
		t.Run(body, func(t *testing.T) {
			assertHTTPThreadMessageDeniesPendingToolApproval(t, body)
		})
	}
}

func assertHTTPThreadMessageDeniesPendingToolApproval(t *testing.T, body string) {
	t.Helper()
	server := newApprovalChatTestServer(t)
	assigned := assignApprovalRoundTripTask(t, server)
	pollApprovalRoundTripTask(t, server, assigned.AssignmentID)
	createApprovalRoundTripRequest(t, server, assigned.AssignmentID)

	reply := postApprovalChatThreadMessage(t, server, assigned, body)
	if reply.AssignmentID != assigned.AssignmentID || reply.ThreadID != assigned.ThreadID {
		t.Fatalf("denial created new work: assigned=%+v reply=%+v", assigned, reply)
	}
	waited := waitApprovalRoundTripDecision(t, server, assigned.AssignmentID)
	if waited.Result.Status != ApprovalDenied || waited.Decision == nil || waited.Decision.Decision != ApprovalDecisionDeny {
		t.Fatalf("denial did not reach the waiting execution: %+v", waited)
	}
	assertApprovalChatHistoryMessage(t, server, assigned.ThreadID, body)
}

func TestHTTPThreadMessageDenialWithoutPendingDoesNotCreateWork(t *testing.T) {
	server := newApprovalChatTestServer(t)
	assigned := assignApprovalRoundTripTask(t, server)
	body := "<p>거절합니다</p>"
	reply := postApprovalChatThreadMessage(t, server, assigned, body)
	if reply.AssignmentID != assigned.AssignmentID || reply.ThreadID != assigned.ThreadID || reply.ActiveStream != nil {
		t.Fatalf("stale denial created work: assigned=%+v reply=%+v", assigned, reply)
	}
	if reply.WorkStatus != AgentWorkStatusFailed || reply.ResultMessage != clientMessageToolApprovalUnavailable {
		t.Fatalf("stale denial did not fail closed: %+v", reply)
	}
	assertApprovalChatHistoryMessage(t, server, assigned.ThreadID, body)
}

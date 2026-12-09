package riidoaiserver

import (
	"testing"
	"time"
)

const (
	approvalChatBody          = "<p>너가 직접 진행해줘 승인할게</p>"
	approvalExecutionChatBody = "<p>go 명령 실행도 해줘</p>"
)

func TestHTTPThreadMessageApprovesPendingToolApproval(t *testing.T) {
	assertHTTPThreadMessageApprovesPendingToolApproval(t, approvalChatBody)
}

func TestHTTPThreadMessageApprovesPendingToolApprovalExecutionReply(t *testing.T) {
	assertHTTPThreadMessageApprovesPendingToolApproval(t, approvalExecutionChatBody)
}

func TestHTTPThreadMessageApprovesPendingToolApprovalKoreanImperative(t *testing.T) {
	assertHTTPThreadMessageApprovesPendingToolApproval(t, "<p>승인해</p>")
}

func TestHTTPThreadMessageApprovesPendingToolApprovalKoreanRequests(t *testing.T) {
	for _, body := range []string{
		"승인해줘", "<p>승인해 줘</p>", "승인해주세요", "<p>승인해 주세요.</p>",
		"허용해줘", "<p>허용해 줘</p>", "허용해주세요", "<p>허용해 주세요!</p>",
	} {
		t.Run(body, func(t *testing.T) {
			assertHTTPThreadMessageApprovesPendingToolApproval(t, body)
		})
	}
}

func TestHTTPThreadMessageApprovesOnlyCurrentToolRequest(t *testing.T) {
	assertHTTPThreadMessageApprovesPendingToolApproval(t, "<p>APPROVE THIS TOOL REQUEST ONLY.</p>")
}

func TestHTTPThreadMessageApprovesPendingToolForMentionedCurrentAgent(t *testing.T) {
	assertHTTPThreadMessageApprovesPendingToolApproval(t, "<p>"+mentionHTML("agent-public-openclaw")+" 승인</p>")
}

func assertHTTPThreadMessageApprovesPendingToolApproval(t *testing.T, body string) {
	t.Helper()
	server := newApprovalChatTestServer(t)
	assigned := assignApprovalRoundTripTask(t, server)
	pollApprovalRoundTripTask(t, server, assigned.AssignmentID)
	createApprovalRoundTripRequest(t, server, assigned.AssignmentID)

	waitDone := make(chan ToolApprovalWaitResponse, 1)
	go func() {
		waitDone <- waitApprovalRoundTripDecision(t, server, assigned.AssignmentID)
	}()
	time.Sleep(50 * time.Millisecond)

	reply := postApprovalChatThreadMessage(t, server, assigned, body)
	if reply.AssignmentID != assigned.AssignmentID || reply.ThreadID != assigned.ThreadID {
		t.Fatalf("approval reply created new work: assigned=%+v reply=%+v", assigned, reply)
	}
	assertApprovalChatWaitApproved(t, waitDone)
	assertApprovalChatHistoryMessage(t, server, assigned.ThreadID, body)
}

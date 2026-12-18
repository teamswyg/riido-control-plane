package riidoaiserver

import (
	"net/http"
	"testing"
)

func TestHTTPThreadMessageApprovalReplyWithoutPendingApprovalDoesNotCreateWork(t *testing.T) {
	for _, body := range []string{"APPROVE THIS TOOL REQUEST ONLY.", "<p>" + mentionHTML("agent-public-openclaw") + " approve this tool request only</p>"} {
		t.Run(body, func(t *testing.T) {
			assertHTTPThreadMessageApprovalReplyWithoutPendingDoesNotCreateWork(t, body)
		})
	}
}

func assertHTTPThreadMessageApprovalReplyWithoutPendingDoesNotCreateWork(t *testing.T, body string) {
	t.Helper()
	server := newApprovalChatTestServer(t)
	assigned := assignApprovalRoundTripTask(t, server)

	sendApprovalChatThreadMessage(t, server, assigned, body, http.StatusBadRequest)
	assertApprovalChatThreadUnchanged(t, server, assigned)
}

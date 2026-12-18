package riidoaiserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func assertApprovalChatThreadUnchanged(t *testing.T, server http.Handler, assigned AIAgentTaskActionResponse) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/v3/client/workspaces/workspace-dev-riid/ai-agent/tasks/task-approval/threads", nil)
	req.Header.Set("Authorization", "Bearer round-trip-token")
	resp := httptest.NewRecorder()
	server.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("history status=%d body=%s", resp.Code, resp.Body.String())
	}
	var out AIAgentTaskThreadHistoryCollectionResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	thread := historyThreadByID(t, out, assigned.ThreadID)
	if len(out.Threads) != 1 || thread.AssignmentID != assigned.AssignmentID || thread.AssignmentState != AgentAssignmentStateQueued || historyMessagesContainBody(thread.Messages, clientMessageToolApprovalUnavailable) {
		t.Fatalf("rejected tool decision mutated the original run: %+v", out.Threads)
	}
}

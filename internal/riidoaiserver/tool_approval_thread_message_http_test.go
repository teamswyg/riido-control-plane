package riidoaiserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newApprovalChatTestServer(t *testing.T) http.Handler {
	t.Helper()
	return newAIAgentClientHTTPTestServer(t, []StaticTokenCredential{{
		PrincipalID: "user-1",
		Token:       "round-trip-token",
		Scopes:      []string{"ai-agent:*", "agent:agent-public-openclaw:*"},
	}})
}

func postApprovalChatThreadMessage(
	t *testing.T,
	server http.Handler,
	assigned AIAgentTaskActionResponse,
	chatBody string,
) AIAgentTaskActionResponse {
	t.Helper()
	return sendApprovalChatThreadMessage(t, server, assigned, chatBody, http.StatusAccepted)
}

func sendApprovalChatThreadMessage(t *testing.T, server http.Handler, assigned AIAgentTaskActionResponse, chatBody string, status int) AIAgentTaskActionResponse {
	t.Helper()
	body, err := json.Marshal(map[string]string{"body": chatBody, "source_message_id": "approval-chat-1"})
	if err != nil {
		t.Fatal(err)
	}
	path := "/v2/client/workspaces/workspace-dev-riid/ai-agent/tasks/task-approval/threads/" + assigned.ThreadID + "/messages"
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(body)))
	req.Header.Set("Authorization", "Bearer round-trip-token")
	resp := httptest.NewRecorder()
	server.ServeHTTP(resp, req)
	if resp.Code != status {
		t.Fatalf("thread message status=%d want=%d body=%s", resp.Code, status, resp.Body.String())
	}
	if status == http.StatusBadRequest {
		if !strings.Contains(resp.Body.String(), clientMessageToolApprovalUnavailable) {
			t.Fatalf("stale tool decision error=%s", resp.Body.String())
		}
		return AIAgentTaskActionResponse{}
	}
	var out AIAgentTaskActionResponse
	if err := json.Unmarshal(resp.Body.Bytes(), &out); err != nil {
		t.Fatalf("thread message json: %v", err)
	}
	return out
}

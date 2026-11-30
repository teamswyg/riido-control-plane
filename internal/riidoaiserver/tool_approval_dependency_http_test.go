package riidoaiserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPToolApprovalDependencyFailuresRemainRetryable(t *testing.T) {
	for _, failure := range []struct {
		name   string
		err    error
		status int
	}{
		{"unavailable", errors.New("private-upstream-marker"), 503},
		{"deadline", context.DeadlineExceeded, 504},
		{"cancelled", context.Canceled, 408},
	} {
		t.Run(failure.name, func(t *testing.T) {
			ops := newDurableApprovalTestOperations(t)
			ops.approvalErr = failure.err
			store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
			defer store.Close()
			server := NewServer(ServerConfig{Assignment: store, AIAgentClient: NewDevelopmentAIAgentClientStore(), Authorizer: assignmentHTTPAuthorizer(t, []string{"agent:*", "ai-agent:*"})}).Handler()
			for _, route := range []struct{ method, path, body string }{
				{"POST", "/v1/agents/agent/tool-approvals", `{"approval_id":"approval","assignment_id":"ack-assignment","task_id":"task","tool_id":"write"}`},
				{"POST", "/v1/agents/agent/tool-approvals/approval/wait", `{"assignment_id":"ack-assignment"}`},
				{"GET", "/v2/client/workspaces/workspace/ai-agent/tasks/task/tool-approvals", ""},
				{"POST", "/v2/client/workspaces/workspace/ai-agent/tasks/task/tool-approvals/approval/decision", `{"assignment_id":"ack-assignment","decision":"approve"}`},
			} {
				req := httptest.NewRequest(route.method, route.path, strings.NewReader(route.body))
				req.Header.Set("Authorization", "Bearer assignment-token")
				response := httptest.NewRecorder()
				server.ServeHTTP(response, req)
				if response.Code != failure.status || strings.Contains(response.Body.String(), "private-upstream-marker") {
					t.Fatalf("%s: status=%d want=%d body=%s", route.path, response.Code, failure.status, response.Body.String())
				}
			}
		})
	}
}

func TestToolApprovalErrorResponsePreservesValidationAndAuthorization(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{
		{errors.New("tool approval missing"), http.StatusBadRequest},
		{assignmentDependencyFailure(ErrAuthorizationForbidden), http.StatusForbidden},
		{assignmentDependencyFailure(ErrAuthorizationUnauthenticated), http.StatusUnauthorized},
		{assignmentDependencyFailure(errToolApprovalConflict), http.StatusServiceUnavailable},
	} {
		if status, _ := toolApprovalErrorResponse(tc.err); status != tc.status {
			t.Fatalf("error %v: status=%d want=%d", tc.err, status, tc.status)
		}
	}
}

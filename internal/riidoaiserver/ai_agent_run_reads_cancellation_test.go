package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRunReadScopeBudgetHonorsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	server, c, _ := runReadsTestServer(t, nil)
	c.err = latestTaskDocumentError{taskReadScopeError{context.DeadlineExceeded}}
	_, err := server.httpRunReadContext(ctx, "viewer-token", defaultAIAgentClientWorkspaceID, "task", "")
	if err == nil || len(c.requests) > 1 {
		t.Fatal("retried a cancelled caller")
	}
	for _, tc := range []struct {
		ctx    context.Context
		status int
	}{{ctx, 408}, {t.Context(), 503}} {
		res := httptest.NewRecorder()
		writeRunReadFailure(res, httptest.NewRequestWithContext(tc.ctx, http.MethodGet, "/", nil), "run_lookup", context.Canceled)
		if res.Code != tc.status {
			t.Fatalf("status=%d want=%d", res.Code, tc.status)
		}
	}
}

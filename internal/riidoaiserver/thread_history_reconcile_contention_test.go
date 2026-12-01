package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type delayedHistoryAssignment struct {
	AssignmentStore
	started chan struct{}
}

func (d delayedHistoryAssignment) LoadAssignmentProjection(ctx context.Context, _ string) (AssignmentProjection, bool, error) {
	close(d.started)
	<-ctx.Done()
	return AssignmentProjection{}, false, ctx.Err()
}

func TestHistoryReconcileDoesNotBlockUnrelatedRequest(t *testing.T) {
	base := NewDevelopmentAIAgentClientStore()
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	if _, err := base.AssignAIAgentTask(t.Context(), principal, "first", AssignAIAgentTaskRequest{
		AgentID: "agent-public-openclaw", AssignmentID: "first-assignment",
	}); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base}
	auth, err := NewStaticTokenAuthorizer([]StaticTokenCredential{{PrincipalID: principal.PrincipalID, Token: "owner-token", Scopes: []string{"ai-agent:*"}}})
	if err != nil {
		t.Fatal(err)
	}
	assignment := delayedHistoryAssignment{started: make(chan struct{})}
	handler := NewServer(ServerConfig{AIAgentClient: store, Authorizer: auth, Assignment: assignment}).Handler()
	request := func(ctx context.Context, task string) (int, string) {
		path := "/v3/client/workspaces/" + principal.WorkspaceID + "/ai-agent/tasks/" + task + "/threads"
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer owner-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	baselineStatus, baselineBody := request(t.Context(), "other")
	if baselineStatus != http.StatusOK {
		t.Fatalf("baseline status %d", baselineStatus)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); request(ctx, "first") }()
	defer func() { cancel(); <-done }()
	select {
	case <-assignment.started:
	case <-time.After(time.Second):
		t.Fatal("first request did not reach assignment lookup")
	}
	other, stop := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer stop()
	start := time.Now()
	if status, body := request(other, "other"); status != http.StatusOK || body != baselineBody {
		t.Fatalf("unrelated history returned %d after %s or changed the response", status, time.Since(start))
	}
}

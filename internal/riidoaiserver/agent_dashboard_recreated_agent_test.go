package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// An agent recreated by the same owner on the same runtime reuses the deleted agent ID.
// Its dashboard must not count or list runs queued for the deleted agent.
func TestAgentDashboardHidesDeletedAgentRunsForRecreatedAgent(t *testing.T) {
	ctx := context.Background()
	aiStore := NewDevelopmentAIAgentClientStore()
	principal := profileColorTestPrincipal()
	first, err := aiStore.CreateAIAgent(ctx, principal, profileColorTestRequest("first agent"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := aiStore.DeleteAIAgent(ctx, principal, first.Agent.AgentID); err != nil {
		t.Fatal(err)
	}
	second, err := aiStore.CreateAIAgent(ctx, principal, profileColorTestRequest("recreated agent"))
	if err != nil {
		t.Fatal(err)
	}
	agentID := second.Agent.AgentID
	if agentID != first.Agent.AgentID || second.Agent.CreatedAt.IsZero() {
		t.Fatalf("fixture did not exercise agent id reuse: %q != %q", agentID, first.Agent.AgentID)
	}
	state := newStoreState()
	runs := []struct {
		id       string
		queuedAt time.Time
	}{
		{"deleted-agent-run", second.Agent.CreatedAt.Add(-24 * time.Hour)},
		{"current-agent-run", second.Agent.CreatedAt.Add(time.Minute)},
	}
	for _, run := range runs {
		applyAssignmentToState(&state, Assignment{ID: run.id, TaskID: run.id, AgentID: agentID, WorkspaceID: defaultAIAgentClientWorkspaceID, State: AssignmentCompleted, CreatedAt: run.queuedAt, UpdatedAt: run.queuedAt})
	}
	store := newStoreWithConfig(StoreConfig{}, state)
	defer store.Close()
	contextReader := &dashboardTestContext{}
	server := NewServer(ServerConfig{Assignment: store, AIAgentClient: aiStore, Authorizer: dashboardTestAuthorizer{}, TaskContext: contextReader})
	req := httptest.NewRequest(http.MethodGet, "/v2/client/workspaces/"+defaultAIAgentClientWorkspaceID+"/ai-agent/agents/"+agentID+"/dashboard?page=1", nil)
	req.Header.Set("Authorization", "Bearer viewer-token")
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var view AgentDashboardResponse
	if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view.Total != 1 || view.CompletedRuns != 1 || len(view.History) != 1 || view.History[0].AssignmentID != "current-agent-run" {
		t.Fatalf("deleted agent history leaked: %s", response.Body.String())
	}
	if len(contextReader.calls) != 1 || contextReader.calls[0] != "current-agent-run" {
		t.Fatalf("task metadata requested for deleted agent runs: %v", contextReader.calls)
	}
}

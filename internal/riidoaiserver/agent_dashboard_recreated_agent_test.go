package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func recreatedAgentTestPrincipal() AuthorizationResult {
	return AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
}

func recreatedAgentTestRequest() CreateAgentConfigurationRequest {
	return CreateAgentConfigurationRequest{Name: "recreated agent", Visibility: AgentVisibilityPrivate, RuntimeID: "runtime-cursor-dev", ModelID: stringPtr("cursor-auto")}
}

func TestAIAgentClientRecreateOnSameRuntimeGetsFreshAgentID(t *testing.T) {
	ctx := context.Background()
	store := NewDevelopmentAIAgentClientStore()
	principal := recreatedAgentTestPrincipal()
	first, err := store.CreateAIAgent(ctx, principal, recreatedAgentTestRequest())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.DeleteAIAgent(ctx, principal, first.Agent.AgentID); err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateAIAgent(ctx, principal, recreatedAgentTestRequest())
	if err != nil {
		t.Fatal(err)
	}
	if second.Agent.AgentID == first.Agent.AgentID {
		t.Fatalf("recreated agent reused deleted agent id %q", first.Agent.AgentID)
	}
	for _, id := range []string{first.Agent.AgentID, second.Agent.AgentID} {
		if !strings.HasPrefix(id, "agent-user-1-runtime-cursor-dev-") {
			t.Fatalf("agent id %q lost its readable owner/runtime prefix", id)
		}
	}
}

func TestAgentDashboardHidesRunsQueuedBeforeAgentCreation(t *testing.T) {
	ctx := context.Background()
	aiStore := NewDevelopmentAIAgentClientStore()
	created, err := aiStore.CreateAIAgent(ctx, recreatedAgentTestPrincipal(), recreatedAgentTestRequest())
	if err != nil {
		t.Fatal(err)
	}
	agentID := created.Agent.AgentID
	stale := created.Agent.CreatedAt.Add(-30 * 24 * time.Hour)
	fresh := created.Agent.CreatedAt.Add(time.Minute)
	state := newStoreState()
	// A deleted agent's run recorded under the same agent ID must not leak into the new agent.
	applyAssignmentToState(&state, Assignment{ID: "stale-run", TaskID: "stale-task", AgentID: agentID, WorkspaceID: defaultAIAgentClientWorkspaceID, State: AssignmentCompleted, CreatedAt: stale, UpdatedAt: stale})
	applyAssignmentToState(&state, Assignment{ID: "fresh-run", TaskID: "fresh-task", AgentID: agentID, WorkspaceID: defaultAIAgentClientWorkspaceID, State: AssignmentCompleted, CreatedAt: fresh, UpdatedAt: fresh})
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
	if view.Total != 1 || view.CompletedRuns != 1 || len(view.History) != 1 || view.History[0].AssignmentID != "fresh-run" || strings.Contains(response.Body.String(), "stale-run") {
		t.Fatalf("history predating agent creation leaked: %s", response.Body.String())
	}
	if len(contextReader.calls) != 1 || contextReader.calls[0] != "fresh-task" {
		t.Fatalf("metadata calls=%v", contextReader.calls)
	}
}

func TestScopeAgentDashboardRunsKeepsUndatedRunsAndViewerWorkspace(t *testing.T) {
	createdAt := time.Date(2026, 3, 1, 9, 0, 0, 0, time.UTC)
	runs := []AgentDashboardRun{
		{Assignment: Assignment{ID: "before", CreatedAt: createdAt.Add(-time.Hour)}},
		{Assignment: Assignment{ID: "same-instant", CreatedAt: createdAt}},
		{Assignment: Assignment{ID: "undated"}},
		{Assignment: Assignment{ID: "foreign", WorkspaceID: "workspace-other", CreatedAt: createdAt.Add(time.Hour)}},
	}
	ids := func(scoped []AgentDashboardRun) string {
		out := make([]string, 0, len(scoped))
		for _, run := range scoped {
			out = append(out, run.Assignment.ID)
		}
		return strings.Join(out, ",")
	}
	if got := ids(scopeAgentDashboardRuns(runs, AgentClientRecord{AgentID: "agent", CreatedAt: createdAt}, "workspace-a")); got != "same-instant,undated" {
		t.Fatalf("scoped runs=%s", got)
	}
	if got := ids(scopeAgentDashboardRuns(runs, AgentClientRecord{AgentID: "agent"}, "workspace-a")); got != "before,same-instant,undated" {
		t.Fatalf("legacy agent without created_at runs=%s", got)
	}
}

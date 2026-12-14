package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// An agent recreated on the same runtime without retained task threads reuses the agent ID
// of the deleted agent. Its dashboard must not show runs queued for the deleted agent.
func TestAgentDashboardHidesDeletedIncarnationRunsForRecreatedAgent(t *testing.T) {
	ctx := context.Background()
	aiStore := NewDevelopmentAIAgentClientStore()
	principal := profileColorTestPrincipal()
	first, err := aiStore.CreateAIAgent(ctx, principal, profileColorTestRequest("first incarnation"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := aiStore.DeleteAIAgent(ctx, principal, first.Agent.AgentID); err != nil {
		t.Fatal(err)
	}
	second, err := aiStore.CreateAIAgent(ctx, principal, profileColorTestRequest("second incarnation"))
	if err != nil {
		t.Fatal(err)
	}
	agentID := second.Agent.AgentID
	if agentID != first.Agent.AgentID {
		t.Fatalf("fixture did not exercise agent id reuse: %q != %q", agentID, first.Agent.AgentID)
	}
	state := newStoreState()
	runs := map[string]time.Time{
		"deleted-incarnation-run": second.Agent.CreatedAt.Add(-24 * time.Hour),
		"current-incarnation-run": second.Agent.CreatedAt.Add(time.Minute),
	}
	for id, at := range runs {
		applyAssignmentToState(&state, Assignment{ID: id, TaskID: id, AgentID: agentID, WorkspaceID: defaultAIAgentClientWorkspaceID, State: AssignmentCompleted, CreatedAt: at, UpdatedAt: at})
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
	if view.Total != 1 || view.CompletedRuns != 1 || len(view.History) != 1 || view.History[0].AssignmentID != "current-incarnation-run" {
		t.Fatalf("deleted incarnation history leaked: %s", response.Body.String())
	}
	if len(contextReader.calls) != 1 || contextReader.calls[0] != "current-incarnation-run" {
		t.Fatalf("metadata calls=%v", contextReader.calls)
	}
}

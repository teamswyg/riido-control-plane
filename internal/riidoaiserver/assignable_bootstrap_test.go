package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type assignableReadProbe struct {
	*DevelopmentAIAgentClientStore
	calls int
}

func (s *assignableReadProbe) ListAIAgentTaskAssignableAgents(ctx context.Context, p AuthorizationResult, task string) (AgentClientListResponse, error) {
	s.calls++
	list, err := s.DevelopmentAIAgentClientStore.ListAIAgentTaskAssignableAgents(ctx, p, task)
	list.runtimeView = s.DevelopmentAIAgentClientStore
	return list, err
}

func (s *assignableReadProbe) BootstrapAIAgentClient(context.Context, AuthorizationResult, ClientKind) (ClientBootstrapResponse, error) {
	panic("must reuse the same native view")
}

func TestAssignableBootstrapReusesAuthorizedProjection(t *testing.T) {
	store := &assignableReadProbe{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore()}
	server := NewServer(ServerConfig{Authorizer: dashboardTestAuthorizer{}, AIAgentClient: store})
	req := httptest.NewRequest(http.MethodGet, "/v2/client/workspaces/"+defaultAIAgentClientWorkspaceID+"/ai-agent/tasks/task-1/assignable-agents?include_bootstrap=1", nil)
	req.Header.Set("Authorization", "Bearer viewer")
	w := httptest.NewRecorder()
	server.Handler().ServeHTTP(w, req)
	var list AgentClientListResponse
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &list) != nil || store.calls != 1 || list.Bootstrap == nil || len(list.Bootstrap.Agents) == 0 {
		t.Fatalf("status=%d calls=%d bootstrap missing", w.Code, store.calls)
	}
}

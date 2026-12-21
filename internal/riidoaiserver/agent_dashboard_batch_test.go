package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDashboardTaskBatchFiltersAndBounds(t *testing.T) {
	var sizes []int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req externalAuthorizerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.BearerToken != "viewer" || req.Request.WorkspaceID != "ws" || r.Header.Get(ExternalAuthorizerAPIKeyHeader) != "service" {
			t.Error("incorrect authorizer request")
		}
		ids := req.Request.DashboardIDs
		sizes = append(sizes, len(ids))
		visible := []AIAgentTaskContextComponent{}
		for _, id := range ids {
			if id != "secret" {
				visible = append(visible, AIAgentTaskContextComponent{ID: id, Title: "Visible", KeyNumber: "K-1"})
			}
		}
		_ = json.NewEncoder(w).Encode(externalAuthorizerResponse{SchemaVersion: ExternalAuthorizerResponseSchemaVersion, Allowed: true, PrincipalID: "user", DashboardTasks: &visible})
	}))
	defer server.Close()
	a, err := NewExternalHTTPAuthorizer(ExternalHTTPAuthorizerConfig{Endpoint: server.URL, APIKey: "service"})
	if err != nil {
		t.Fatal(err)
	}
	s := Server{config: ServerConfig{Authorizer: a}}
	runs := []AgentDashboardRun{{Assignment: Assignment{TaskID: "secret"}}}
	for i := range 100 {
		runs = append(runs, AgentDashboardRun{Assignment: Assignment{TaskID: fmt.Sprint(i)}})
	}
	viewer := AuthorizationResult{PrincipalID: "user", WorkspaceID: "ws"}
	got, err := s.dashboardTasks(t.Context(), "viewer", viewer, append(runs, runs...))
	if err != nil || len(got) != 100 || got["secret"].ID != "" || got["1"].Title != "Visible" || fmt.Sprint(sizes) != "[100 1]" {
		t.Fatalf("tasks=%d sizes=%v err=%v", len(got), sizes, err)
	}
	viewer.PrincipalID = "different"
	if _, err := s.dashboardTasks(t.Context(), "viewer", viewer, runs); err == nil {
		t.Fatal("accepted identity mismatch")
	}
}

package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// Two independent servers and native adapters share only the test DynamoDB
// HTTP endpoint. Each round simulates the desktop's paired reads on each
// server, a reconnect and an assignment routed to the opposite replica.
func TestCrossReplicaRosterDuringReconnect(t *testing.T) {
	f := newReplicaEligibility(t)
	base := "/v2/client/workspaces/" + f.principal.WorkspaceID + "/ai-agent"
	const rounds = 8
	scopes := []string{"ai-agent:*"}
	for i := range rounds {
		scopes = append(scopes, fmt.Sprintf("task:load-%d:read", i))
	}
	var handlers [2]http.Handler
	var clients [2]*PersistentAIAgentClientStore
	for i := range handlers {
		reader, store := newMembershipDynamoReplica(t, f.shared)
		clients[i] = reader
		handlers[i] = NewServer(ServerConfig{AIAgentClient: reader, Assignment: store, TaskContext: replicaLoadTaskContext{}, Authorizer: aiAgentClientHTTPAuthorizer(t, scopes, f.principal.PrincipalID)}).Handler()
	}
	assignments := map[string]bool{}
	for i := range rounds {
		task := fmt.Sprintf("load-%d", i)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for index, h := range handlers {
			for _, path := range []string{"/bootstrap?client_kind=desktop_webview", "/tasks/" + task + "/assignable-agents"} {
				for range 4 {
					wg.Go(func() {
						<-start
						req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, base+path, nil)
						req.Header.Set("Authorization", "Bearer ai-agent-token")
						out := httptest.NewRecorder()
						h.ServeHTTP(out, req)
						var result struct{ Agents []AgentClientRecord }
						if out.Code != http.StatusOK || json.Unmarshal(out.Body.Bytes(), &result) != nil || !containsString(aiAgentIDs(result.Agents), replicaAgentID) {
							t.Errorf("round %d replica %d %s: status %d missing online agent", i, index, path, out.Code)
						}
					})
				}
			}
		}
		wg.Go(func() {
			<-start
			if _, err := clients[i%2].ConnectAIAgentDevice(t.Context(), f.principal, "presence-machine"); err != nil {
				t.Errorf("round %d reconnect: %v", i, err)
			}
		})
		close(start)
		created := createProviderMultiAssignment(t, handlers[1-i%2], base, "ai-agent-token", task, replicaAgentID)
		wg.Wait()
		if created.AssignmentID == "" || assignments[created.AssignmentID] {
			t.Fatalf("round %d missing or duplicate assignment", i)
		}
		assignments[created.AssignmentID] = true
		if t.Failed() {
			return
		}
	}
}

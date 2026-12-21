package riidoaiserver

import (
	"context"
	"net/http"
	"testing"
	"time"
)

const replicaAgentID = "replica-agent"

func newReplicaEligibility(t *testing.T) *runtimePresenceScenario {
	t.Helper()
	f := newRuntimePresenceScenario(t)
	s := f.snapshot
	s.Agents = append(s.Agents, AgentClientRecord{AgentID: replicaAgentID, Name: "test", OwnerPrincipalID: f.principal.PrincipalID, WorkspaceID: f.principal.WorkspaceID, RuntimeID: f.request.Runtimes[0].RuntimeID, Visibility: AgentVisibilityPrivate})
	s.ExpectedVersion, s.Version = s.Version, s.Version+1
	other := newSnapshotDynamoDBStore(t, time.Now().UTC(), f.shared.server.URL, nil)
	t.Cleanup(func() { _ = other.Close() })
	if err := other.SaveAIAgentClientSnapshot(t.Context(), s); err != nil {
		t.Fatal(err)
	}
	f.snapshot = s
	f.request.UptimeSeconds = 600
	if _, err := f.writer.SyncAIAgentDaemonRuntimeSnapshot(t.Context(), f.principal, f.request); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestCrossReplicaAssignmentUsesCurrentPresence(t *testing.T) {
	f := newReplicaEligibility(t)
	base := "/v2/client/workspaces/" + f.principal.WorkspaceID + "/ai-agent"
	const token = "ai-agent-token"
	for _, action := range []string{"list", "assign"} {
		t.Run(action, func(t *testing.T) {
			reader, store := newMembershipDynamoReplica(t, f.shared)
			if _, ok := reader.LookupAgent(replicaAgentID); ok {
				t.Fatal("expected stale local clock")
			}
			h := NewServer(ServerConfig{AIAgentClient: reader, Assignment: store, TaskContext: &assignmentHTTPTaskContextReader{contextSnapshot: aiAgentTaskContextHTTPFixture()}, Authorizer: aiAgentClientHTTPAuthorizer(t, []string{"ai-agent:*", "task:component-a:read"}, f.principal.PrincipalID)}).Handler()
			if action == "list" {
				var result AgentClientListResponse
				aiAgentSmokeDecode(t, aiAgentSmokeRequest(t, h, http.MethodGet, base+"/tasks/component-a/assignable-agents", token, "", http.StatusOK), &result)
				if !containsString(aiAgentIDs(result.Agents), replicaAgentID) {
					t.Fatal("fresh online agent missing from selection")
				}
				return
			}
			created := createProviderMultiAssignment(t, h, base, token, "component-a", replicaAgentID)
			if created.AssignmentID == "" {
				t.Fatal("assignment not created")
			}
		})
	}
}

type replicaLoadTaskContext struct{}

func (replicaLoadTaskContext) GetAIAgentTaskContext(ctx context.Context, id string) (AIAgentTaskContext, error) {
	task := aiAgentTaskContextHTTPFixture()
	task.Component.ID = id
	return task, ctx.Err()
}

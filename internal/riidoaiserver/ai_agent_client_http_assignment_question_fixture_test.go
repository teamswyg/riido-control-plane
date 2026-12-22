package riidoaiserver

import (
	"net/http"
	"testing"
	"time"

	providercatalog "github.com/teamswyg/riido-contracts/provider/catalog"
)

func newAssignmentQuestionHTTPTestServer(t *testing.T) http.Handler {
	t.Helper()
	now := time.Now().UTC()
	client := NewDevelopmentAIAgentClientStore()
	client.workspaceID = "workspace-example"
	client.agents = map[string]AgentClientRecord{
		"agent-editor": {
			AgentID: "agent-editor", OwnerPrincipalID: "reader", WorkspaceID: "workspace-example",
			Name: "Brochure editor", Visibility: AgentVisibilityPrivate,
			RuntimeID: "runtime-example", RuntimeKind: RuntimeKindCodex,
			ModelID: providercatalog.DefaultCodexModelID, WorkStatus: AgentWorkStatusIdle,
		},
	}
	client.devices = []DeviceRecord{
		{
			DeviceID: "device-example", OwnerPrincipalID: "reader", DaemonLastSeenAt: now,
			ConnectedWorkspaceIDs: []string{"workspace-example"},
			Runtimes: []RuntimeRecord{
				{
					RuntimeID: "runtime-example", DeviceID: "device-example", DaemonID: "daemon-example",
					OwnerPrincipalID: "reader", Kind: RuntimeKindCodex,
					Availability: RuntimeAvailabilityOnline, DetectionState: RuntimeDetectionStateDetected,
					LastDetectedAt: now,
					Models:         []RuntimeModelRecord{{ModelID: providercatalog.DefaultCodexModelID, IsDefault: true}},
				},
			},
		},
	}
	daemon := DeviceDaemonRecord{
		DeviceID: "device-example", DaemonID: "daemon-example", OwnerPrincipalID: "reader",
		LastSeenAt: now, Availability: DaemonAvailabilityOnline,
	}
	client.daemons = map[string]DeviceDaemonRecord{daemonStorageKey(daemon): daemon}
	client.taskThreads = map[string][]AIAgentTaskThreadRecord{}
	client.events = nil
	assignments := NewStoreWithConfig(StoreConfig{AgentRegistry: client})
	t.Cleanup(assignments.Close)
	authorizer, err := NewStaticTokenAuthorizer([]StaticTokenCredential{
		{
			PrincipalID: "reader", Token: "example-token",
			Scopes: []string{"ai-agent:*", "agent:agent-editor:poll", "agent:agent-editor:events:write"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return NewServer(ServerConfig{
		AIAgentClient: client, Assignment: assignments, Authorizer: authorizer,
		TaskContext: &assignmentHTTPRequestTaskContextReader{contextSnapshot: AIAgentTaskContext{
			Component: AIAgentTaskContextComponent{ID: "task-brochure", ComponentType: "task", Title: "Draft a workshop brochure"},
			Document:  AIAgentTaskContextDocument{Content: "Prepare a brochure for the spring workshop.", ContentFormat: "text"},
		}},
	}).Handler()
}

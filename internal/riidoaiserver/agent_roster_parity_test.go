package riidoaiserver

import (
	"reflect"
	"testing"
	"time"
)

func TestRosterReadMatchesFullSnapshot(t *testing.T) {
	now := time.Now().UTC()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{
		ThreadID: "thread", TaskID: "task", AgentID: "agent-a", AssignmentID: "finished",
		AssignmentState: AgentAssignmentStateCompleted, StartedAt: now,
		Message: "message", ResultMessage: "result", Lines: []AgentThreadProgressLine{{Seq: 1, Message: "progress", ObservedAt: now}},
	}}
	full := NewDevelopmentAIAgentClientStore()
	if err := full.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	roster := NewDevelopmentAIAgentClientStore()
	if err := roster.restoreAgentReadSnapshot(snapshot, agentReadBootstrap); err != nil {
		t.Fatal(err)
	}
	for _, user := range []string{"user-1", "user-2"} {
		principal := AuthorizationResult{WorkspaceID: "workspace-dev", PrincipalID: user}
		read := func(store *DevelopmentAIAgentClientStore) []any {
			bootstrap, err := store.BootstrapAIAgentClient(t.Context(), principal, ClientKindWeb)
			if err != nil {
				t.Fatal(err)
			}
			eligible, err := store.ListAIAgentTaskAssignableAgents(t.Context(), principal, "task")
			if err != nil {
				t.Fatal(err)
			}
			profiles, err := store.ListWorkspaceAssignedAgentProfiles(t.Context(), principal)
			if err != nil {
				t.Fatal(err)
			}
			return []any{bootstrap, eligible, profiles}
		}
		if !reflect.DeepEqual(read(full), read(roster)) {
			t.Fatalf("roster changed for %s", user)
		}
	}
}

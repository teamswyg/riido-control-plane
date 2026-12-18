package riidoaiserver

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestWorkspaceProfileReadDoesNotWaitForWriterOrExposeSpeculation(t *testing.T) {
	now := time.Now().UTC()
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{ThreadID: "thread", TaskID: "task", AgentID: "agent-a", AssignmentID: "assignment", WorkStatus: AgentWorkStatusRunning, AssignmentState: AgentAssignmentStateRunning, StartedAt: now}}
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	base := NewDevelopmentAIAgentClientStore()
	if err := base.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	// A writer owns the lock and has not committed its new name.
	base.mu.Lock()
	agent := base.agents["agent-a"]
	agent.Name = "uncommitted"
	base.agents["agent-a"] = agent
	base.mu.Unlock()
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base, snapshotStore: fixture.store}
	store.operationMu.Lock()
	defer store.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: snapshot.WorkspaceID}
	response, err := store.ListWorkspaceAssignedAgentProfiles(ctx, principal)
	if err != nil {
		t.Fatalf("committed read waited for writer: %v", err)
	}
	expected := NewDevelopmentAIAgentClientStore()
	if err := expected.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	want, err := expected.ListWorkspaceAssignedAgentProfiles(t.Context(), principal)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(response, want) {
		t.Fatal("profile read differs from committed projection")
	}
	if store.version != 0 || base.agents["agent-a"].Name != "uncommitted" {
		t.Fatal("read changed writer state")
	}
}

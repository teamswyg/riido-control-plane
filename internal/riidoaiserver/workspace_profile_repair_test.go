package riidoaiserver

import (
	"testing"
	"time"
)

func TestWorkspaceProfileStaleRepairStillCommitsAndSurvivesRestart(t *testing.T) {
	now := time.Now().UTC()
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{ThreadID: "thread", TaskID: "task", AgentID: "agent-a", AssignmentID: "old", WorkStatus: AgentWorkStatusRunning, AssignmentState: AgentAssignmentStateRunning, StartedAt: now.Add(-48 * time.Hour)}}
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: fixture.store}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: snapshot.WorkspaceID}
	if _, err := store.ListWorkspaceAssignedAgentProfiles(t.Context(), principal); err != nil {
		t.Fatal(err)
	}
	current, ok, err := fixture.store.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !ok {
		t.Fatalf("repair not persisted: %t %v", ok, err)
	}
	thread := current.TaskThreads["task"][0]
	if taskThreadHasActiveStream(thread) || thread.AssignmentState != AgentAssignmentStateFailed {
		t.Fatalf("stale thread not repaired: %+v", thread)
	}
	restarted, err := OpenPersistentAIAgentClientStore(t.Context(), nil, fixture.store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := restarted.ListWorkspaceAssignedAgentProfiles(t.Context(), principal); err != nil {
		t.Fatal(err)
	}
	if taskThreadHasActiveStream(restarted.taskThreads["task"][0]) {
		t.Fatal("restart restored stale execution")
	}
}

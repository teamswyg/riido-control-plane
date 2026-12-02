package riidoaiserver

import (
	"testing"
	"time"
)

func TestWorkspaceProfileReadGroupKeepsVisibilityAndNewCommit(t *testing.T) {
	now := time.Now().UTC()
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	snapshot := snapshotTestRecord(now)
	snapshot.Version = 1
	snapshot.TaskThreads["task-private"] = []AIAgentTaskThreadRecord{{
		ThreadID: "thread-private", TaskID: "task-private", AgentID: "agent-a",
		AssignmentID: "asn-private", WorkStatus: AgentWorkStatusRunning,
		AssignmentState: AgentAssignmentStateRunning, StartedAt: now,
	}}
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: fixture.store}
	owner := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}
	other := AuthorizationResult{PrincipalID: "user-2", WorkspaceID: "workspace-dev"}
	newRead := func(principal AuthorizationResult) workspaceProfileRead {
		return workspaceProfileRead{ctx: t.Context(), principal: principal, result: make(chan workspaceProfileReadResult, 1)}
	}
	ownerRead, otherRead := newRead(owner), newRead(other)
	group, _ := store.workspaceProfileReads.join(ownerRead)
	store.workspaceProfileReads.join(otherRead)
	store.runWorkspaceProfileReadGroup(t.Context(), group)
	for i, read := range []workspaceProfileRead{ownerRead, otherRead} {
		result := <-read.result
		_, visible := result.response.AssignedAgentProfiles["task-private"]
		if result.err != nil || visible != (i == 0) {
			t.Fatalf("reader %d: visible=%t err=%v", i, visible, result.err)
		}
	}
	snapshot.ExpectedVersion, snapshot.Version = 1, 2
	snapshot.Agents[0].Visibility = AgentVisibilityPublic
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	response, err := store.ListWorkspaceAssignedAgentProfiles(t.Context(), other)
	if _, visible := response.AssignedAgentProfiles["task-private"]; err != nil || !visible {
		t.Fatalf("later reader did not see new commit: visible=%t err=%v", visible, err)
	}
}

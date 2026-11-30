package riidoaiserver

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestWorkspaceProfilesDoNotWaitForUnrelatedSnapshotWrite(t *testing.T) {
	now := fixedSnapshotTestNow()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads = map[string][]AIAgentTaskThreadRecord{"task": {{TaskID: "task", ThreadID: "thread", AgentID: "agent-a", AssignmentID: "assignment", AssignmentState: AgentAssignmentStateRunning, StartedAt: now}}}
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	expectedModel := NewDevelopmentAIAgentClientStore()
	if err := expectedModel.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}
	expected, err := expectedModel.ListWorkspaceAssignedAgentProfiles(t.Context(), principal)
	if err != nil || len(expected.AssignedAgentProfiles) == 0 {
		t.Fatalf("fixture invalid: %v", err)
	}
	base := NewDevelopmentAIAgentClientStore()
	base.agents = map[string]AgentClientRecord{"uncommitted": {AgentID: "uncommitted"}}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base, snapshotStore: f.store, snapshotClock: func() time.Time { return now }, version: 99}
	f.store.partHashes = map[string]string{"sentinel": "unchanged"}
	store.operationMu.Lock()
	defer store.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	got, err := store.ListWorkspaceAssignedAgentProfiles(ctx, principal)
	if err != nil {
		t.Fatalf("profile read blocked behind unrelated snapshot write: %v", err)
	}
	if !reflect.DeepEqual(got, expected) {
		t.Fatal("committed profile projection changed response")
	}
	if store.version != 99 || len(base.agents) != 1 || base.agents["uncommitted"].AgentID == "" || !reflect.DeepEqual(f.store.partHashes, map[string]string{"sentinel": "unchanged"}) {
		t.Fatal("read projection changed live state or write fences")
	}
}

package riidoaiserver

import (
	"fmt"

	"testing"
	"time"
)

func TestRosterReadSkipsClosedProgressOnly(t *testing.T) {
	now := time.Now().UTC()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	snapshot := snapshotTestRecord(now)
	states := []AgentAssignmentState{AgentAssignmentStateCompleted, AgentAssignmentStateRunning, AgentAssignmentStateStopping}
	for i, state := range states {
		id := fmt.Sprint(i)
		snapshot.TaskThreads[id] = []AIAgentTaskThreadRecord{{
			ThreadID: id, TaskID: id, AssignmentID: "assignment-" + id, AgentID: "agent-a", AssignmentState: state, StartedAt: now.Add(-25 * time.Hour),
			Message: "message", ResultMessage: "result", Lines: []AgentThreadProgressLine{{Message: "Recent activity", ObservedAt: now}},
		}}
	}
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f.store}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}
	for _, kind := range []aiAgentReadProjection{agentReadBootstrap, agentReadProfiles, agentReadReconcile, agentReadHistory, agentReadSync} {
		var view *DevelopmentAIAgentClientStore
		var err error
		if kind == agentReadProfiles {
			view, err = store.workspaceProfileReadModel(t.Context())
		} else {
			view, _, _, err = store.nativeAgentReadView(t.Context(), kind, principal)
		}
		if err != nil || view == nil {
			t.Fatalf("kind %d: unexpectedly required repair or failed: %v", kind, err)
		}
		for i := range states {
			id := fmt.Sprint(i)
			got := view.taskThreads[id][0]
			needLines := i != 0 || kind == agentReadHistory || kind == agentReadSync
			if (len(got.Lines) != 0) != needLines || got.AssignmentID != "assignment-"+id {
				t.Errorf("kind %d: thread %s: got %d lines, assignment %q", kind, id, len(got.Lines), got.AssignmentID)
			}
		}
	}
}

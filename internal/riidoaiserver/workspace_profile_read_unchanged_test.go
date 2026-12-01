package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestWorkspaceProfileUnchangedExecutionDoesNotTakeWriteLock(t *testing.T) {
	now := fixedSnapshotTestNow()
	snapshot := snapshotTestRecord(now)
	snapshot.Version = 1
	thread := AIAgentTaskThreadRecord{
		TaskID: "task", ThreadID: "thread", AgentID: "agent-a", AssignmentID: "assignment",
		AssignmentState: AgentAssignmentStateRunning, WorkStatus: AgentWorkStatusRunning, StartedAt: now,
	}
	projection := AssignmentProjection{Assignment: Assignment{
		ID: thread.AssignmentID, TaskID: thread.TaskID, AgentID: thread.AgentID,
		State: AssignmentRunning, UpdatedAt: now,
	}}
	response := assignmentEventActionResponse(thread, projection.Assignment.State, "", nil)
	thread.AssignmentState, thread.WorkStatus = response.AssignmentState, response.WorkStatus
	thread.CommentKind, thread.ConfirmationReason = response.CommentKind, response.ConfirmationReason
	snapshot.TaskThreads[thread.TaskID] = []AIAgentTaskThreadRecord{thread}
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	view := NewDevelopmentAIAgentClientStore()
	if err := view.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	reader := &recordingAssignmentProjectionReader{projections: map[string]AssignmentProjection{thread.AssignmentID: projection}}
	if changed, err := view.ReconcileAIAgentActiveThreadProjections(t.Context(), AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}, "", reader); changed || err != nil {
		t.Fatalf("fixture must require no repair: changed=%v err=%v", changed, err)
	}
	store := &PersistentAIAgentClientStore{
		DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(),
		snapshotStore:                 fixture.store, snapshotClock: func() time.Time { return now },
		snapshotReloadInterval: time.Minute, snapshotLastReloadAt: now,
	}
	handler := newWorkspaceProfilesErrorTestServer(t, nil, store, workspaceProfileAssignmentFixture{recordingAssignmentProjectionReader: reader})
	store.operationMu.Lock()
	defer store.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v2/client/workspaces/workspace-dev/ai-agent/tasks/assigned-agent-profiles", nil)
	req.Header.Set("Authorization", "Bearer user-token")
	result := httptest.NewRecorder()
	handler.ServeHTTP(result, req)
	if result.Code != http.StatusOK {
		t.Fatalf("unchanged committed active assignment waited for the write lock: HTTP %d", result.Code)
	}
}

package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

type workspaceProfilesAssignmentFixture struct {
	AssignmentStore
	*recordingAssignmentProjectionReader
}

func TestWorkspaceProfilesHTTPDoesNotWaitForUnrelatedSnapshotWrite(t *testing.T) {
	now := fixedSnapshotTestNow()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads = map[string][]AIAgentTaskThreadRecord{
		"task": {
			{
				TaskID: "task", ThreadID: "thread", AgentID: "agent-a",
				AssignmentID: "assignment", AssignmentState: AgentAssignmentStateRunning, StartedAt: now,
			},
		},
	}
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{
		DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(),
		snapshotStore:                 fixture.store, snapshotClock: func() time.Time { return now },
	}
	assignments := &recordingAssignmentProjectionReader{}
	handler := newWorkspaceProfilesErrorTestServer(t, nil, store, workspaceProfilesAssignmentFixture{
		recordingAssignmentProjectionReader: assignments,
	})
	store.operationMu.Lock()
	defer store.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet,
		"/v2/client/workspaces/workspace-dev/ai-agent/tasks/assigned-agent-profiles", nil)
	req.Header.Set("Authorization", "Bearer user-token")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("profile request status = %d, body = %s", resp.Code, resp.Body.String())
	}
	if got := assignments.loadedAssignmentIDs(); !reflect.DeepEqual(got, []string{"assignment"}) {
		t.Fatalf("profile request did not reconcile the visible assignment: %v", got)
	}
}

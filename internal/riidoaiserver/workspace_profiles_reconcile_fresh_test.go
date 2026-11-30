package riidoaiserver

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestWorkspaceProfilesHTTPRepairsLatestCommitDespiteCachedSnapshot(t *testing.T) {
	now := fixedSnapshotTestNow()
	old := snapshotTestRecord(now)
	old.Version = 1
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), old); err != nil {
		t.Fatal(err)
	}
	base := NewDevelopmentAIAgentClientStore()
	if err := base.restoreSnapshot(old); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{
		DevelopmentAIAgentClientStore: base, snapshotStore: f.store, version: 1,
		snapshotClock: func() time.Time { return now }, snapshotReloadInterval: time.Minute, snapshotLastReloadAt: now,
	}
	newer := workspaceProfilesRepairSnapshot(now)
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), newer); err != nil {
		t.Fatal(err)
	}
	reader := &recordingAssignmentProjectionReader{projections: map[string]AssignmentProjection{
		"assignment": {Assignment: Assignment{ID: "assignment", TaskID: "task", AgentID: "agent-a", State: AssignmentCompleted, UpdatedAt: now}},
	}}
	for range 2 {
		handler := newWorkspaceProfilesErrorTestServer(t, nil, store, workspaceProfilesAssignmentFixture{recordingAssignmentProjectionReader: reader})
		req := httptest.NewRequest(http.MethodGet, "/v2/client/workspaces/workspace-dev/ai-agent/tasks/assigned-agent-profiles", nil)
		req.Header.Set("Authorization", "Bearer user-token")
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		if resp.Code != http.StatusOK {
			t.Fatalf("profile request status = %d, body = %s", resp.Code, resp.Body.String())
		}
	}
	got, found, err := f.store.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !found {
		t.Fatalf("load saved repair: found=%t err=%v", found, err)
	}
	if got.Version != 3 || len(got.TaskThreads["task"]) != 1 || got.TaskThreads["task"][0].AssignmentState != AgentAssignmentStateCompleted {
		t.Fatalf("latest thread was not durably repaired once: version=%d", got.Version)
	}
	private := got.TaskThreads["private-task"]
	if len(private) != 1 || private[0].AssignmentID != "private-assignment" ||
		private[0].AssignmentState != AgentAssignmentStateRunning {
		t.Fatal("repair changed a thread outside the viewer's scope")
	}
	if gotIDs := reader.loadedAssignmentIDs(); !reflect.DeepEqual(gotIDs, []string{"assignment", "assignment"}) {
		t.Fatalf("unexpected projection reads: %v", gotIDs)
	}
	if !reflect.DeepEqual(got.TaskThreadMessages, newer.TaskThreadMessages) ||
		!reflect.DeepEqual(got.DeviceCredentials, newer.DeviceCredentials) ||
		!reflect.DeepEqual(got.TaskAgentMemberships, newer.TaskAgentMemberships) {
		t.Fatal("repair changed unrelated messages, credentials, or membership generations")
	}
}

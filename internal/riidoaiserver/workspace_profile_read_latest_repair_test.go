package riidoaiserver

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestWorkspaceProfileRepairSeesLatestCommittedExecution(t *testing.T) {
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
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base, snapshotStore: f.store, version: 1, snapshotClock: func() time.Time { return now }, snapshotReloadInterval: time.Minute, snapshotLastReloadAt: now}
	newer := snapshotTestRecord(now)
	newer.Version, newer.ExpectedVersion = 2, 1
	newer.TaskThreadMessages = conversationSnapshotForTest(200).TaskThreadMessages
	newer.DeviceCredentials = []AIAgentClientDeviceCredentialSnapshot{{
		DeviceID: "device-a", OwnerPrincipalID: "user-1", WorkspaceID: "workspace-dev",
		SecretHashSHA256: strings.Repeat("a", 64), IssuedAt: now,
	}}

	newer.TaskThreads = map[string][]AIAgentTaskThreadRecord{"task": {{TaskID: "task", ThreadID: "thread", AgentID: "agent-a", AssignmentID: "assignment", AssignmentState: AgentAssignmentStateRunning, WorkStatus: AgentWorkStatusRunning, StartedAt: now}}}
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), newer); err != nil {
		t.Fatal(err)
	}
	reader := &recordingAssignmentProjectionReader{projections: map[string]AssignmentProjection{"assignment": {Assignment: Assignment{ID: "assignment", TaskID: "task", AgentID: "agent-a", State: AssignmentCompleted, UpdatedAt: now}}}}
	for i := range 2 {
		handler := newWorkspaceProfilesErrorTestServer(t, nil, store, workspaceProfileAssignmentFixture{recordingAssignmentProjectionReader: reader})
		req := httptest.NewRequest(http.MethodGet, "/v2/client/workspaces/workspace-dev/ai-agent/tasks/assigned-agent-profiles", nil)
		req.Header.Set("Authorization", "Bearer user-token")
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		if resp.Code != http.StatusOK {
			t.Fatalf("request %d: status %d body %s", i, resp.Code, resp.Body.String())
		}
	}
	got, found, err := f.store.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !found {
		t.Fatalf("load: %v", err)
	}
	if got.Version != 3 {
		t.Fatalf("expected exactly one repair commit, version=%d", got.Version)
	}
	if !reflect.DeepEqual(got.TaskThreadMessages, newer.TaskThreadMessages) || !reflect.DeepEqual(got.DeviceCredentials, newer.DeviceCredentials) {
		t.Fatal("repair did not preserve unrelated committed messages and credentials")
	}
	if got.TaskThreads["task"][0].AssignmentState != AgentAssignmentStateCompleted {
		t.Fatalf("new committed thread stayed %s after two HTTP reconciliations while assignment is complete; cached live state missed the repair", got.TaskThreads["task"][0].AssignmentState)
	}
}

type workspaceProfileAssignmentFixture struct {
	AssignmentStore
	*recordingAssignmentProjectionReader
}

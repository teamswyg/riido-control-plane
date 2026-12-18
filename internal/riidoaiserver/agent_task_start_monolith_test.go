package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// RIID-9332: only an actual run start reports the task start to the monolith,
// as the run's requester, with the service key.
func TestAgentRunStartReportsTaskStartToMonolith(t *testing.T) {
	var calls []map[string]string
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != agentTaskStartPath || r.Header.Get(CommentDeliveryKeyHeader) != "key" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls = append(calls, body)
		_, _ = w.Write([]byte(`{"changed":true}`))
	}))
	defer endpoint.Close()
	server := NewServer(ServerConfig{CommentDelivery: CommentDeliveryConfig{EvidenceBaseURL: endpoint.URL, Key: "key"}})
	base := TaskEvent{WorkspaceID: "ws", TeamID: "team", TaskID: "task", AssignmentID: "asn", CreatedBy: "requester"}

	for _, event := range []TaskEvent{
		withEvent(base, EventAssignmentQueued, AssignmentQueued),
		withEvent(base, EventAssignmentReady, AssignmentQueued),
		withEvent(base, EventAssignmentStateUpdated, AssignmentQueued),
		withEvent(base, EventAssignmentCompleted, AssignmentCompleted),
	} {
		if err := server.reportAgentTaskStart(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}
	if len(calls) != 0 {
		t.Fatalf("non-start events reported: %v", calls)
	}
	for _, event := range []TaskEvent{
		withEvent(base, EventAssignmentRunning, AssignmentRunning),
		withEvent(base, EventAssignmentStateUpdated, AssignmentRunning),
	} {
		if err := server.reportAgentTaskStart(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]string{"workspace_id": "ws", "team_id": "team", "task_id": "task", "requester_principal_id": "requester"}
	if len(calls) != 2 || calls[0]["requester_principal_id"] != want["requester_principal_id"] || calls[0]["task_id"] != want["task_id"] || calls[0]["workspace_id"] != want["workspace_id"] || calls[0]["team_id"] != want["team_id"] {
		t.Fatalf("calls = %v", calls)
	}
	missingRequester := withEvent(base, EventAssignmentRunning, AssignmentRunning)
	missingRequester.CreatedBy = ""
	if err := server.reportAgentTaskStart(context.Background(), missingRequester); err != nil || len(calls) != 2 {
		t.Fatalf("run without requester reported: %v %v", err, calls)
	}
}

func withEvent(event TaskEvent, kind string, state AssignmentState) TaskEvent {
	event.Type = kind
	event.State = state
	return event
}

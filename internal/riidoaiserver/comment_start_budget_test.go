package riidoaiserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Hold the conversation writer across Ready. The real comment handler,
// assignment journal and lease validation must still admit the execution.
func TestCommentStartBudgetWithBusyConversationWriter(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	client, store := newMembershipDynamoReplica(t, f)
	const key = "comment-publication-fixture-key-32"
	e := verifiedCommentDelivery{
		EventID: "event", CommentID: "comment", RootCommentID: "root", TaskID: "task",
		AgentID: "agent-public-openclaw", WorkspaceID: defaultAIAgentClientWorkspaceID, PrincipalID: "user-1",
		Body:    "Compare plans A and B and produce a cost table for ten people.",
		Context: AIAgentTaskContext{Component: AIAgentTaskContextComponent{ID: "task", ComponentType: "task", Title: "Compare plans"}},
	}
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _ = json.NewEncoder(w).Encode(e) }))
	defer endpoint.Close()
	s := NewServer(ServerConfig{AIAgentClient: client, Assignment: store, CommentDelivery: CommentDeliveryConfig{EvidenceBaseURL: endpoint.URL, Key: key}})
	s.commentReactions = nil
	s.config.Authorizer = assignmentHTTPAuthorizer(t, []string{"agent:" + e.AgentID + ":events:write"})
	r := httptest.NewRequest(http.MethodPost, "/internal/agent-comment-deliveries", strings.NewReader(`{"event_id":"event"}`))
	r.Header.Set(CommentDeliveryKeyHeader, key)
	w := httptest.NewRecorder()
	start := time.Now()
	s.handleCommentDelivery(w, r)
	if w.Code != http.StatusAccepted {
		t.Fatalf("intake %d %s", w.Code, w.Body.String())
	}
	b, _ := client.LookupDaemonBinding(e.AgentID)
	poll, err := store.PollAgent(t.Context(), e.AgentID, PollRequest{DaemonID: b.DaemonID, DeviceID: b.DeviceID, RuntimeID: b.RuntimeID})
	if err != nil || poll.Assignment == nil {
		t.Fatalf("claim: %v", err)
	}
	a := *poll.Assignment
	req := AgentEventRequest{AssignmentID: a.ID, TaskID: e.TaskID, DaemonID: b.DaemonID, DeviceID: b.DeviceID, RuntimeID: b.RuntimeID, State: AssignmentReady, EventType: EventAssignmentReady, Message: "daemon ready", Metadata: map[string]string{"assignment_event_key": "ready:execution", "lease_token": a.LeaseToken}}
	httpFixture := recoveryProjectionHTTPFixture{server: s, current: a}
	if err := client.operationMu.lockContext(t.Context()); err != nil {
		t.Fatal(err)
	}
	released := make(chan struct{})
	timer := time.AfterFunc(4*time.Second, func() { client.operationMu.Unlock(); close(released) })
	defer func() {
		if timer.Stop() {
			client.operationMu.Unlock()
		} else {
			<-released
		}
	}()
	ready := httpFixture.post(t, req, http.StatusOK)
	if ready.Assignment == nil || ready.Assignment.LeaseToken != a.LeaseToken || ready.Event.State != AssignmentReady {
		t.Fatal("lost execution authority")
	}
	req.State, req.EventType, req.Message = AssignmentRunning, EventAssignmentRunning, "started"
	req.Metadata = map[string]string{"assignment_event_key": "running:execution"}
	if _, err = store.RecordAgentEvent(t.Context(), a.AgentID, req); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)
	t.Logf("local admission through durable Running: %v", elapsed)
	if elapsed > 3*time.Second {
		t.Fatal("conversation writer blocked admission")
	}
}

package riidoaiserver

import (
	"context"
	"net/http"
	"testing"
)

func commentStartFixture(t *testing.T) (Server, *conditionalTestOperations, *retryProjectionRecorder, AgentEventRequest) {
	t.Helper()
	ops, req := lifecycleACKFixture(t, AssignmentLeased)
	ops.projection.Assignment.RequestID = "comment:source"
	ops.projection.Assignment.ID = "asn-request-comment"
	req.AssignmentID = ops.projection.Assignment.ID
	req.State, req.EventType, req.Message = AssignmentReady, EventAssignmentReady, "daemon ready"
	req.Metadata["assignment_event_key"], req.Metadata["lease_token"] = "ready:execution", "lease"
	store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	t.Cleanup(store.Close)
	recorder := &retryProjectionRecorder{handlerRecorderStore: &handlerRecorderStore{}, fail: true}
	server := Server{assignment: store, aiAgent: recorder, config: ServerConfig{Authorizer: assignmentHTTPAuthorizer(t, []string{"agent:agent:events:write"})}}
	return server, ops, recorder, req
}

func TestCommentStartReadyIndependentOfConversationSave(t *testing.T) {
	s, ops, recorder, req := commentStartFixture(t)
	first := recordAgentEventHTTP(t, s, req)
	second := recordAgentEventHTTP(t, s, req)
	if first.Code != http.StatusOK || second.Code != http.StatusOK || first.Body.String() != second.Body.String() || len(ops.records) != 1 || len(ops.projection.EventACKs) != 1 {
		t.Fatalf("Ready and retry must return the same committed receipt before conversation save: %d %d", first.Code, second.Code)
	}
	req.Metadata = map[string]string{"assignment_event_key": "running:1"}
	req.State, req.EventType, req.Message = AssignmentRunning, EventAssignmentRunning, "starting"
	if w := recordAgentEventHTTP(t, s, req); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("visible event failed open: %d", w.Code)
	}
	recorder.fail = false
	if w := recordAgentEventHTTP(t, s, req); w.Code != http.StatusOK || recorder.eventCalls != 1 {
		t.Fatalf("running retry %d, projected %d", w.Code, recorder.eventCalls)
	}
}

func TestCommentStartRejectsUncommittedOrChangedReady(t *testing.T) {
	s, ops, _, req := commentStartFixture(t)
	req.Metadata["lease_token"] = "other"
	if w := recordAgentEventHTTP(t, s, req); w.Code == http.StatusOK || len(ops.records) > 0 {
		t.Fatal("accepted stale lease")
	}
	req.Metadata["lease_token"] = "lease"
	req.Metadata["extra"] = "visible"
	if w := recordAgentEventHTTP(t, s, req); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("nonstandard event bypassed projection: %d", w.Code)
	}
}

func TestCommentStartPreflightAndStorageFailure(t *testing.T) {
	s, ops, _, req := commentStartFixture(t)
	ops.projection.Assignment.RuntimeProvider = "codex"
	ops.saveErr = context.DeadlineExceeded
	if w := recordAgentEventHTTP(t, s, req); w.Code != http.StatusGatewayTimeout || len(ops.records) != 0 {
		t.Fatalf("failed save authorized Ready: %d", w.Code)
	}
	ops.saveErr = nil
	if w := recordAgentEventHTTP(t, s, req); w.Code != http.StatusOK {
		t.Fatal(w.Code)
	}
	recovery := recoveryEventRequest(ops.projection.Assignment)
	if w := recordAgentEventHTTP(t, s, recovery); w.Code != http.StatusOK || len(ops.records) != 2 {
		t.Fatalf("preflight should not wait on history: %d", w.Code)
	}
}

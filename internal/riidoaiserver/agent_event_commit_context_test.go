package riidoaiserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEventCredentialReadsCommittedDeviceWithoutWriter(t *testing.T) {
	snapshot, enrollment, agentID := deviceHeartbeatTestSnapshot(t)
	db := &heartbeatAuthorizationSnapshotFixture{memoryAIAgentClientSnapshotStore: memoryAIAgentClientSnapshotStore{snapshot: snapshot, ok: true}}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: db}
	store.operationMu.Lock()
	defer store.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	req := AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionEventsWrite, AgentID: agentID}
	auth, err := store.AuthorizeDeviceCredential(ctx, enrollment.DeviceID, enrollment.DeviceSecret, req)
	if err != nil || auth.PrincipalID != "heartbeat-owner" || auth.heartbeatBinding != nil {
		t.Fatalf("event authorization: %v", err)
	}
	if _, err = store.AuthorizeDeviceCredential(ctx, enrollment.DeviceID, "invalid", req); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatalf("bad credential: %v", err)
	}
	db.ok = false
	if _, err = store.AuthorizeDeviceCredential(ctx, enrollment.DeviceID, enrollment.DeviceSecret, req); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatalf("missing snapshot: %v", err)
	}
	if db.loads != 0 || db.saves != 0 || db.heartbeatReads != 3 {
		t.Fatal("credential read shared the writer or reused an old view")
	}
}

type committedEventRecorder struct {
	*handlerRecorderStore
	observed context.Context
}

func (s *committedEventRecorder) RecordAIAgentAssignmentEvent(ctx context.Context, _ string, _ AgentEventRequest, _ TaskEvent) error {
	s.observed = ctx
	return ctx.Err()
}

func TestCommittedAgentEventOutlivesCallerWithinBound(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	store := &handlerAssignmentStore{record: func(c context.Context, _ string, _ AgentEventRequest) (AgentEventResponse, error) {
		cancel()
		if c.Err() == nil {
			t.Fatal("detached before durable acknowledgement")
		}
		return AgentEventResponse{SchemaVersion: SchemaVersion, Event: TaskEvent{EventID: "asn:7", AgentID: "agent", AssignmentID: "asn", State: AssignmentRunning}}, nil
	}}
	rec := &committedEventRecorder{handlerRecorderStore: &handlerRecorderStore{}}
	server := Server{assignment: store, aiAgent: rec, config: ServerConfig{Authorizer: assignmentHTTPAuthorizer(t, []string{"agent:agent:events:write"})}}
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(`{"assignment_id":"asn","task_id":"task","state":"running"}`))
	req.Header.Set("Authorization", "Bearer assignment-token")
	response := httptest.NewRecorder()
	server.handleAgentEvent(response, req, "agent")
	if response.Code != 200 || rec.observed == nil {
		t.Fatalf("projection after commit: %d", response.Code)
	}
	deadline, ok := rec.observed.Deadline()
	if !ok || time.Until(deadline) > 35*time.Second || rec.observed.Err() == nil {
		t.Fatal("missing bounded lifetime or cleanup")
	}
}

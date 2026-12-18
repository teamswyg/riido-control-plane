package riidoaiserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCommittedSyncQueueRefusesOverflow(t *testing.T) {
	output := make(chan ClientStreamEvent, 32)
	for range cap(output) {
		if !enqueueCommittedSnapshotEvent(t.Context(), output, ClientStreamEvent{EventType: agentSnapshotSyncEvent}) {
			t.Fatal("queue rejected before capacity")
		}
	}
	if enqueueCommittedSnapshotEvent(t.Context(), output, ClientStreamEvent{EventType: agentSnapshotSyncEvent}) {
		t.Fatal("overflow accepted and silently lost control packet")
	}
	if len(output) != cap(output) {
		t.Fatal("overflow discarded an admitted control packet")
	}
}

func TestCommittedSyncRevokedAuthorizationClosesBeforeRefresh(t *testing.T) {
	ticks := make(chan time.Time, 1)
	ticks <- time.Now()
	request := httptest.NewRequest(http.MethodGet, "/events?sync=1", nil)
	request.Header.Set(aiAgentTokenHeader, "revoked-token")
	state := &agentSnapshotSyncState{principal: AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}}
	server := NewServer(ServerConfig{Authorizer: aiAgentClientHTTPAuthorizer(t, []string{"ai-agent:*"}, "user-1")})
	output := server.committedSnapshotLive(t.Context(), request, state, nil, ticks)
	select {
	case _, ok := <-output:
		if ok {
			t.Fatal("revoked stream published control")
		}
	case <-time.After(time.Second):
		t.Fatal("revoked stream did not close")
	}
}

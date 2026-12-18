package riidoaiserver

import (
	"context"
	"net/http"
	"slices"
	"time"
)

func (s Server) serveCommittedSnapshotStream(w http.ResponseWriter, r *http.Request, principal AuthorizationResult) {
	client := s.aiAgent.(*PersistentAIAgentClientStore)
	ctx := context.WithValue(r.Context(), agentSnapshotSyncContextKey{}, true)
	if reader, ok := s.assignment.(AssignmentProjectionReader); ok {
		ctx = context.WithValue(ctx, agentSnapshotProjectionReaderKey{}, reader)
	}
	state := &agentSnapshotSyncState{client: client, principal: principal}
	cursors, err := state.refresh(ctx)
	if err != nil {
		writeAIAgentClientError(w, err)
		return
	}
	_, live, stop, err := client.SubscribeAIAgentClientEvents(ctx, principal)
	if err != nil {
		writeAIAgentClientError(w, err)
		return
	}
	defer stop()
	initial := ClientStreamEvent{EventType: agentSnapshotSyncEvent, Payload: agentSnapshotSyncEventData{EventType: agentSnapshotSyncEvent, Protocol: "committed-v1", WorkspaceID: principal.WorkspaceID, Reset: true, Cursors: cursors, PresenceReliable: state.presenceReliable}}
	if r.URL.Query().Get("replay") == "1" {
		serveAIAgentClientEventStream(w, r, []ClientStreamEvent{initial}, nil)
		return
	}
	ticks := time.NewTicker(agentSnapshotSyncInterval)
	defer ticks.Stop()
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	merged := s.committedSnapshotLive(streamCtx, r, state, live, ticks.C)
	serveAIAgentClientEventStream(w, r.WithContext(streamCtx), []ClientStreamEvent{initial}, merged, func(ctx context.Context, event ClientStreamEvent) (ClientStreamEvent, bool) {
		if event.EventType == agentSnapshotSyncEvent {
			return event, true
		}
		return s.clientEventForDelivery(r.WithContext(ctx), principal, event)
	})
}

func (s Server) snapshotSyncAuthorized(ctx context.Context, r *http.Request, principal AuthorizationResult) bool {
	token, ok := requestToken(r)
	if !ok || s.config.Authorizer == nil {
		return false
	}
	current, err := s.config.Authorizer.Authorize(ctx, token, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionStream, WorkspaceID: principal.WorkspaceID})
	return err == nil && current.PrincipalID == principal.PrincipalID && slices.Equal(current.Roles, principal.Roles) && (current.WorkspaceID == "" || current.WorkspaceID == principal.WorkspaceID)
}

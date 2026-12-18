package riidoaiserver

import (
	"context"
	"net/http"
)

func (s Server) committedSnapshotPulse(ctx context.Context, r *http.Request, state *agentSnapshotSyncState) (ClientStreamEvent, error) {
	if !s.snapshotSyncAuthorized(ctx, r, state.principal) {
		return ClientStreamEvent{}, ErrAuthorizationForbidden
	}
	cursors, err := state.refresh(ctx)
	if err != nil {
		return ClientStreamEvent{}, err
	}
	return ClientStreamEvent{EventType: agentSnapshotSyncEvent, Payload: agentSnapshotSyncEventData{EventType: agentSnapshotSyncEvent, Protocol: "committed-v1", WorkspaceID: state.principal.WorkspaceID, Cursors: cursors, PresenceReliable: state.presenceReliable}}, nil
}

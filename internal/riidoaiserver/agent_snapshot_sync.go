package riidoaiserver

import (
	"context"
	"time"
)

const (
	agentSnapshotSyncEvent    = "agent_snapshot_sync"
	agentSnapshotSyncInterval = 5 * time.Second
)

// No bodies, identities of other users, or raw storage keys cross this boundary.
type agentSnapshotSyncCursors struct {
	Threads    string `json:"threads"`
	Membership string `json:"membership"`
	Bootstrap  string `json:"bootstrap"`
	Presence   string `json:"presence"`
}
type agentSnapshotSyncEventData struct {
	EventType        string                   `json:"event_type"`
	Protocol         string                   `json:"protocol"`
	WorkspaceID      string                   `json:"workspace_id"`
	Reset            bool                     `json:"reset"`
	Cursors          agentSnapshotSyncCursors `json:"cursors"`
	PresenceReliable bool                     `json:"presence_reliable"`
}
type (
	agentSnapshotSyncContextKey struct{}
	agentSnapshotSyncState      struct {
		client           *PersistentAIAgentClientStore
		principal        AuthorizationResult
		view             *DevelopmentAIAgentClientStore
		version          int64
		presenceReliable bool
		history          streamHistoryKey
		threadCursor     string
	}
)

func (s *agentSnapshotSyncState) refresh(ctx context.Context) (agentSnapshotSyncCursors, error) {
	native := s.client.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	version, err := native.dashboardSnapshotVersion(ctx)
	if err != nil {
		return agentSnapshotSyncCursors{}, err
	}
	if s.view == nil || version != s.version {
		if err := s.loadCommittedView(ctx); err != nil {
			return agentSnapshotSyncCursors{}, err
		}
	}
	candidates := s.view.reconcilableActiveTaskThreadProjectionCandidates(s.principal, "")
	if err := s.repairMissedProjection(ctx, candidates); err != nil {
		return agentSnapshotSyncCursors{}, err
	}
	if s.view == nil {
		if err := s.loadCommittedView(ctx); err != nil {
			return agentSnapshotSyncCursors{}, err
		}
	}

	s.presenceReliable = native.mergeRuntimePresence(ctx, s.view, s.principal, s.client.snapshotNow().UTC())
	s.client.mu.Lock()
	s.client.preserveRuntimeSnapshotLivenessLocked(s.view.devices, s.view.daemons, s.view.deviceCredentials)
	s.client.mu.Unlock()
	cursors, err := s.view.syncCursors(ctx, s.principal, s.threadCursor)
	if err == nil {
		s.threadCursor = cursors.Threads
	}
	return cursors, err
}

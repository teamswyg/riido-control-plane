package riidoaiserver

import "context"

// A request-owned projection; nil view on a native store means recovery is needed.
func (s *PersistentAIAgentClientStore) nativeAgentReadView(ctx context.Context, kind aiAgentReadProjection, principal AuthorizationResult) (*DevelopmentAIAgentClientStore, int64, bool, error) {
	return s.nativeReadViewWithPresence(ctx, kind, principal, "")
}

func (s *PersistentAIAgentClientStore) nativeReadViewWithPresence(ctx context.Context, kind aiAgentReadProjection, principal AuthorizationResult, bindingDeviceID string) (*DevelopmentAIAgentClientStore, int64, bool, error) {
	native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	if !ok || native == nil {
		return nil, 0, false, nil
	}
	snapshot, found, err := native.loadReadProjection(ctx, kind)
	if err != nil {
		return nil, 0, true, err
	}
	if !found {
		return nil, 0, true, errAIAgentSnapshotConflict
	}
	view := NewDevelopmentAIAgentClientStore()
	if err := view.restoreAgentReadSnapshot(snapshot, kind); err != nil {
		return nil, 0, true, err
	}
	if kind != agentReadRuntime && view.repairStaleActiveTaskThreads(s.snapshotNow().UTC()) {
		return nil, snapshot.Version, true, nil
	}
	if kind == agentReadRuntime || kind == agentReadBootstrap || kind == agentReadSync {
		if kind != agentReadSync {
			native.mergeSelectedPresence(ctx, view, principal, s.snapshotNow().UTC(), bindingDeviceID)
		}
		// Preserve only identity-fenced heartbeat timestamps, never durable authority.
		s.mu.Lock()
		s.preserveRuntimeSnapshotLivenessLocked(view.devices, view.daemons, view.deviceCredentials)
		s.mu.Unlock()
	}
	return view, snapshot.Version, true, ctx.Err()
}

func (s *PersistentAIAgentClientStore) reloadAgentReadRecovery(ctx context.Context, native bool) error {
	if native {
		return s.forceReloadMembershipSnapshot(ctx)
	}
	return s.reloadSnapshot(ctx)
}

// A stale thread forces repair on the writer. Its durable reload also
// needs the same cross-replica liveness overlay as an ordinary roster.
func (s *PersistentAIAgentClientStore) recoverAgentRoster(ctx context.Context, native bool, principal AuthorizationResult) error {
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return err
	}
	if native {
		store := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
		store.mergeRuntimePresence(ctx, s.DevelopmentAIAgentClientStore, principal, s.snapshotNow().UTC())
	}
	return ctx.Err()
}

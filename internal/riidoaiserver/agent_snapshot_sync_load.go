package riidoaiserver

import "context"

func (s *agentSnapshotSyncState) loadCommittedView(ctx context.Context) error {
	view, version, _, err := s.client.nativeAgentReadView(ctx, agentReadSync, s.principal)
	if err != nil {
		return err
	}
	if view == nil {
		// Stale TTL recovery remains on the authoritative writer path.
		if _, err := s.client.ListWorkspaceAssignedAgentProfiles(ctx, s.principal); err != nil {
			return err
		}
		view, version, _, err = s.client.nativeAgentReadView(ctx, agentReadSync, s.principal)
		if err != nil {
			return err
		}
		if view == nil {
			return errAIAgentSnapshotConflict
		}
	}
	s.view, s.version = view, version
	return nil
}

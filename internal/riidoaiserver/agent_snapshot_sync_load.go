package riidoaiserver

import "context"

func (s *agentSnapshotSyncState) loadCommittedView(ctx context.Context) error {
	read := &streamRead{previous: s.view, last: s.history}
	view, version, _, err := s.client.nativeAgentReadView(context.WithValue(ctx, streamReadKey{}, read), agentReadSync, s.principal)
	if err != nil {
		return err
	}
	if view == nil {
		// Stale TTL recovery remains on the authoritative writer path.
		if _, err := s.client.ListWorkspaceAssignedAgentProfiles(ctx, s.principal); err != nil {
			return err
		}
		read = &streamRead{}
		view, version, _, err = s.client.nativeAgentReadView(context.WithValue(ctx, streamReadKey{}, read), agentReadSync, s.principal)
		if err != nil {
			return err
		}
		if view == nil {
			return errAIAgentSnapshotConflict
		}
	}
	if !read.reused {
		s.threadCursor = ""
	}
	s.history = read.current
	s.view, s.version = view, version
	return nil
}

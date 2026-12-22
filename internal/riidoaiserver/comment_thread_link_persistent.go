package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) RegisterCommentThreadLink(ctx context.Context, taskID, assignmentID string, req AssignAIAgentTaskRequest) (parent string, registered bool, err error) {
	err = s.mutateCommentThreadLink(ctx, func() (mutateErr error) {
		parent, registered, mutateErr = s.DevelopmentAIAgentClientStore.RegisterCommentThreadLink(ctx, taskID, assignmentID, req)
		return mutateErr
	})
	if err != nil {
		return "", false, err
	}
	return parent, registered, nil
}

func (s *PersistentAIAgentClientStore) ReleaseCommentThreadLink(ctx context.Context, assignmentID string) error {
	return s.mutateCommentThreadLink(ctx, func() error {
		return s.DevelopmentAIAgentClientStore.ReleaseCommentThreadLink(ctx, assignmentID)
	})
}

func (s *PersistentAIAgentClientStore) mutateCommentThreadLink(ctx context.Context, mutate func() error) error {
	if err := s.operationMu.lockContext(ctx); err != nil {
		return err
	}
	defer s.operationMu.Unlock()
	// The save writes the whole cached snapshot, so it starts from a fresh load
	// and commits only if no other part changed since; otherwise it reloads.
	s.requireSnapshotReload()
	err := retryOnSnapshotConflict(func() error {
		if err := s.reloadSnapshot(ctx); err != nil {
			return err
		}
		if err := mutate(); err != nil {
			return err
		}
		return s.saveSnapshot(context.WithValue(ctx, commentThreadLinkMutationContextKey{}, true))
	})
	if err != nil { // Never let another writer persist a link change that failed.
		s.requireSnapshotReload()
	}
	return err
}

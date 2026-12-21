package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) RegisterCommentThreadLink(ctx context.Context, taskID, assignmentID string, req AssignAIAgentTaskRequest) error {
	return s.mutateCommentThreadLink(ctx, func() error {
		return s.DevelopmentAIAgentClientStore.RegisterCommentThreadLink(ctx, taskID, assignmentID, req)
	})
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
	return retryOnSnapshotConflict(func() error {
		if err := s.reloadSnapshot(ctx); err != nil {
			return err
		}
		if err := mutate(); err != nil {
			return err
		}
		return s.saveSnapshot(ctx)
	})
}

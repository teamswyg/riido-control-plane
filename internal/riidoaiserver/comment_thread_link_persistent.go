package riidoaiserver

import (
	"context"
	"errors"
)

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

// mutateCommentThreadLink retries when another replica advanced the snapshot:
// the failed save marks a reload, so the next attempt starts from its change.
func (s *PersistentAIAgentClientStore) mutateCommentThreadLink(ctx context.Context, mutate func() error) error {
	if err := s.operationMu.lockContext(ctx); err != nil {
		return err
	}
	defer s.operationMu.Unlock()
	for attempt := 1; ; attempt++ {
		if err := s.reloadSnapshot(ctx); err != nil {
			return err
		}
		if err := mutate(); err != nil {
			return err
		}
		err := s.saveSnapshot(ctx)
		if err == nil || attempt == 3 || !(errors.Is(err, errTaskAgentSnapshotChanged) || errors.Is(err, errAIAgentSnapshotConflict)) {
			return err
		}
	}
}

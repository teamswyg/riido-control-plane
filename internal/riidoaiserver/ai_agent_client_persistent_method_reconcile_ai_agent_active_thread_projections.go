package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ReconcileAIAgentActiveThreadProjections(ctx context.Context, principal AuthorizationResult, taskID string, reader AssignmentProjectionReader) (bool, error) {
	return s.reconcileActiveThreadProjections(ctx, principal, taskID, reader, false)
}

func (s *PersistentAIAgentClientStore) reconcileActiveThreadProjections(ctx context.Context, principal AuthorizationResult, taskID string, reader AssignmentProjectionReader, fresh bool) (bool, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return false, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshotWithPolicy(ctx, fresh); err != nil {
		return false, err
	}
	changed, err := s.DevelopmentAIAgentClientStore.ReconcileAIAgentActiveThreadProjections(ctx, principal, taskID, reader)
	if err != nil || !changed {
		return changed, err
	}
	return changed, s.saveSnapshot(ctx)
}

package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ReconcileAIAgentActiveThreadProjections(ctx context.Context, principal AuthorizationResult, taskID string, reader AssignmentProjectionReader) (bool, error) {
	if reader == nil {
		return false, ctx.Err()
	}
	if native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && native != nil {
		return s.reconcileThreadHistoryProjections(ctx, principal, taskID, reader, nil)
	}
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return false, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadThreadHistorySnapshot(ctx); err != nil {
		return false, err
	}
	changed, err := s.DevelopmentAIAgentClientStore.ReconcileAIAgentActiveThreadProjections(ctx, principal, taskID, reader)
	if err != nil || !changed {
		return changed, err
	}
	return changed, s.saveThreadHistorySnapshot(ctx)
}

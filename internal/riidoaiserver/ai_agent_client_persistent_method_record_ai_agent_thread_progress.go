package riidoaiserver

import "context"

// A progress batch is already in the assignment journal. When another replica
// advanced the snapshot, reapply it to the committed state here: the progress
// route reports a projection failure as a client error, not a retry.
func (s *PersistentAIAgentClientStore) RecordAIAgentThreadProgress(ctx context.Context, agentID string, req AgentThreadProgressBatchRequest) (response AgentThreadProgressBatchResponse, err error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return AgentThreadProgressBatchResponse{}, err
	}
	defer s.operationMu.Unlock()
	err = retryOnSnapshotConflict(func() error {
		if err := s.reloadSnapshot(ctx); err != nil {
			return err
		}
		var applyErr error
		if response, applyErr = s.DevelopmentAIAgentClientStore.RecordAIAgentThreadProgress(ctx, agentID, req); applyErr != nil || response.AcceptedLines == 0 {
			return applyErr
		}
		return s.saveSnapshot(ctx)
	})
	return response, err
}

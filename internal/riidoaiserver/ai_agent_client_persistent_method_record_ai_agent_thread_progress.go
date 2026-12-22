package riidoaiserver

import "context"

// A progress batch is already in the assignment journal. When another replica
// advanced the snapshot, reapply it to the committed state here: the progress
// route reports a projection failure as a client error, not a retry. Live
// subscribers receive only an attempt whose save committed or may have (a lost
// response); a rejected attempt is discarded.
func (s *PersistentAIAgentClientStore) RecordAIAgentThreadProgress(ctx context.Context, agentID string, req AgentThreadProgressBatchRequest) (response AgentThreadProgressBatchResponse, err error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return AgentThreadProgressBatchResponse{}, err
	}
	defer s.operationMu.Unlock()
	err = retryOnSnapshotConflict(func() error {
		if err := s.reloadSnapshot(ctx); err != nil {
			return err
		}
		attemptCtx, staged := withStagedClientEvents(ctx)
		var stepErr error
		if response, stepErr = s.DevelopmentAIAgentClientStore.RecordAIAgentThreadProgress(attemptCtx, agentID, req); stepErr == nil && response.AcceptedLines > 0 {
			stepErr = s.saveSnapshot(withCommentThreadLinkReader(ctx))
		}
		if stepErr != nil && response.AcceptedLines > 0 {
			s.requireSnapshotReload() // A retry must deduplicate against committed lines.
		}
		s.settleStagedClientEvents(staged, stepErr == nil || snapshotSaveMayHaveCommitted(stepErr))
		return stepErr
	})
	return response, err
}

package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentTaskThreadHistory(ctx context.Context, principal AuthorizationResult, taskID string) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}

	if err := s.reloadThreadHistorySnapshot(ctx); err != nil {
		s.operationMu.Unlock()
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	history, err := s.DevelopmentAIAgentClientStore.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
	s.operationMu.Unlock()
	if err == nil && s.externalMessages != nil {
		return s.externalMessages.addExternalMessages(ctx, principal.WorkspaceID, taskID, history)
	}
	return history, err
}

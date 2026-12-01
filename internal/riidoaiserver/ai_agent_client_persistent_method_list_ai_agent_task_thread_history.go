package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentTaskThreadHistory(ctx context.Context, principal AuthorizationResult, taskID string) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadThreadHistorySnapshot(ctx); err != nil {
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
}

package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentTaskThreads(ctx context.Context, principal AuthorizationResult, taskID string) (AIAgentTaskThreadCollectionResponse, error) {
	view, _, native, err := s.nativeAgentReadView(withTaskRead(ctx, taskID), agentReadHistory, principal)
	if err != nil {
		return AIAgentTaskThreadCollectionResponse{}, err
	}
	if view != nil {
		return view.ListAIAgentTaskThreads(ctx, principal, taskID)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AIAgentTaskThreadCollectionResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return AIAgentTaskThreadCollectionResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListAIAgentTaskThreads(ctx, principal, taskID)
}

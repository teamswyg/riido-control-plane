package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) GetAIAgentTaskThreadStreamSubscription(ctx context.Context, principal AuthorizationResult, taskID string) (AIAgentTaskThreadStreamSubscriptionResponse, error) {
	view, _, native, err := s.nativeAgentReadView(withTaskRead(ctx, taskID), agentReadHistory, principal)
	if err != nil {
		return AIAgentTaskThreadStreamSubscriptionResponse{}, err
	}
	if view != nil {
		return view.GetAIAgentTaskThreadStreamSubscription(ctx, principal, taskID)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AIAgentTaskThreadStreamSubscriptionResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return AIAgentTaskThreadStreamSubscriptionResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.GetAIAgentTaskThreadStreamSubscription(ctx, principal, taskID)
}

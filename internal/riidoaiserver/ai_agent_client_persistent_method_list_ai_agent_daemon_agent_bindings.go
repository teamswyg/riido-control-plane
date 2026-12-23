package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentDaemonAgentBindings(ctx context.Context, principal AuthorizationResult, deviceID string) (AgentRuntimeBindingListResponse, error) {
	view, _, _, err := s.nativeAgentReadView(ctx, agentReadRuntime, principal)
	if err != nil {
		return AgentRuntimeBindingListResponse{}, err
	}
	if view != nil {
		return view.ListAIAgentDaemonAgentBindings(ctx, principal, deviceID)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AgentRuntimeBindingListResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return AgentRuntimeBindingListResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListAIAgentDaemonAgentBindings(ctx, principal, deviceID)
}

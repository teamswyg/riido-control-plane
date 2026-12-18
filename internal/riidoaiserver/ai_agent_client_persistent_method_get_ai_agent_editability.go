package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) GetAIAgentEditability(ctx context.Context, principal AuthorizationResult, agentID string) (AgentEditabilityResponse, error) {
	view, _, native, err := s.nativeAgentReadView(ctx, agentReadBootstrap, principal)
	if err != nil {
		return AgentEditabilityResponse{}, err
	}
	if view != nil {
		return view.GetAIAgentEditability(ctx, principal, agentID)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AgentEditabilityResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return AgentEditabilityResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.GetAIAgentEditability(ctx, principal, agentID)
}

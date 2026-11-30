package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) GetAIAgentEditability(ctx context.Context, principal AuthorizationResult, agentID string) (AgentEditabilityResponse, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return AgentEditabilityResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return AgentEditabilityResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.GetAIAgentEditability(ctx, principal, agentID)
}

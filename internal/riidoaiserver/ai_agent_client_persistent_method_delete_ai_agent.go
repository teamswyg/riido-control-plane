package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) DeleteAIAgent(ctx context.Context, principal AuthorizationResult, agentID string) (DeleteAgentResponse, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return DeleteAgentResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.forceReloadMembershipSnapshot(ctx); err != nil {
		return DeleteAgentResponse{}, err
	}
	response, err := s.DevelopmentAIAgentClientStore.DeleteAIAgent(ctx, principal, agentID)
	if err != nil {
		return response, err
	}
	return response, s.saveSnapshot(ctx)
}

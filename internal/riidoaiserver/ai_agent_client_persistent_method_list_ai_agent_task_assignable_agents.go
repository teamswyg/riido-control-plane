package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentTaskAssignableAgents(ctx context.Context, principal AuthorizationResult, taskID string) (AgentClientListResponse, error) {
	view, _, native, err := s.nativeAgentReadView(ctx, agentReadBootstrap, principal)
	if err != nil {
		return AgentClientListResponse{}, err
	}
	if view != nil {
		result, err := view.ListAIAgentTaskAssignableAgents(ctx, principal, taskID)
		result.runtimeView = view
		return result, err
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AgentClientListResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.recoverAgentRoster(ctx, native, principal); err != nil {
		return AgentClientListResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListAIAgentTaskAssignableAgents(ctx, principal, taskID)
}

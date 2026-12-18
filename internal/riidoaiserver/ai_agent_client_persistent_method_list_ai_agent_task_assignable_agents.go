package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentTaskAssignableAgents(ctx context.Context, principal AuthorizationResult, taskID string) (AgentClientListResponse, error) {
	view, _, native, err := s.nativeAgentReadView(ctx, agentReadBootstrap, principal)
	if err != nil {
		return AgentClientListResponse{}, err
	}
	if view != nil {
		return view.ListAIAgentTaskAssignableAgents(ctx, principal, taskID)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AgentClientListResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return AgentClientListResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListAIAgentTaskAssignableAgents(ctx, principal, taskID)
}

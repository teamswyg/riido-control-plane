package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) UnassignAIAgentTask(ctx context.Context, principal AuthorizationResult, taskID string, req UnassignAIAgentTaskRequest) (AIAgentTaskActionResponse, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return AIAgentTaskActionResponse{}, err
	}
	defer s.operationMu.Unlock()
	return s.mutateTaskAgentMembership(ctx, taskID, req.AgentID, "", req.membershipRemovalFence, false, func() (AIAgentTaskActionResponse, error) {
		return s.DevelopmentAIAgentClientStore.UnassignAIAgentTask(ctx, principal, taskID, req)
	})
}

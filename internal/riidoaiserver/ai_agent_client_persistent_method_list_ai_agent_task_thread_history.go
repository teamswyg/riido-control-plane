package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentTaskThreadHistory(ctx context.Context, principal AuthorizationResult, taskID string) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	view, _, native, err := s.nativeAgentReadView(withTaskRead(ctx, taskID), agentReadHistory, principal)
	if err != nil {
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	if view != nil {
		history, err := view.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
		return s.withExternalThreadMessages(ctx, principal.WorkspaceID, taskID, history, err)
	}
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}

	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		s.operationMu.Unlock()
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	history, err := s.DevelopmentAIAgentClientStore.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
	s.operationMu.Unlock()
	return s.withExternalThreadMessages(ctx, principal.WorkspaceID, taskID, history, err)
}

func (s *PersistentAIAgentClientStore) withExternalThreadMessages(ctx context.Context, workspaceID, taskID string, history AIAgentTaskThreadHistoryCollectionResponse, err error) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	if err == nil && s.externalMessages != nil {
		return s.externalMessages.addExternalMessages(ctx, workspaceID, taskID, history)
	}
	return history, err
}

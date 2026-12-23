package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentTaskThreadHistory(ctx context.Context, principal AuthorizationResult, taskID string) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	return s.taskHistoryAndSources(ctx, principal, taskID, nil)
}

// A comment needs legacy source IDs and messages from the same authorized
// task view. A second transaction can see a different membership generation.
func (s *PersistentAIAgentClientStore) taskHistoryAndSources(ctx context.Context, principal AuthorizationResult, taskID string, sources *AIAgentTaskThreadCollectionResponse) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	read := func(view *DevelopmentAIAgentClientStore) (AIAgentTaskThreadHistoryCollectionResponse, error) {
		history, err := view.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
		if err == nil && sources != nil {
			*sources, err = view.ListAIAgentTaskThreads(ctx, principal, taskID)
		}
		return history, err
	}
	view, _, native, err := s.nativeAgentReadView(withTaskRead(ctx, taskID), agentReadHistory, principal)
	if err != nil {
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	if view != nil {
		history, err := read(view)
		return s.withExternalThreadMessages(ctx, principal.WorkspaceID, taskID, history, err)
	}
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}

	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		s.operationMu.Unlock()
		return AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	history, err := read(s.DevelopmentAIAgentClientStore)
	s.operationMu.Unlock()
	return s.withExternalThreadMessages(ctx, principal.WorkspaceID, taskID, history, err)
}

func (s *PersistentAIAgentClientStore) withExternalThreadMessages(ctx context.Context, workspaceID, taskID string, history AIAgentTaskThreadHistoryCollectionResponse, err error) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	if err == nil && s.externalMessages != nil {
		return s.externalMessages.addExternalMessages(ctx, workspaceID, taskID, history)
	}
	return history, err
}

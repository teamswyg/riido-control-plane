package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) AIAgentClientEvents(ctx context.Context, principal AuthorizationResult) ([]ClientStreamEvent, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return nil, aiAgentClientEventStoreError{cause: err}
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return nil, aiAgentClientEventStoreError{cause: err}
	}
	return s.DevelopmentAIAgentClientStore.AIAgentClientEvents(ctx, principal)
}

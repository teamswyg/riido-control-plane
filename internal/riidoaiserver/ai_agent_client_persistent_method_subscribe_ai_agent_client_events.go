package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) SubscribeAIAgentClientEvents(ctx context.Context, principal AuthorizationResult) ([]ClientStreamEvent, <-chan ClientStreamEvent, func(), error) {
	if committed, _ := ctx.Value(agentSnapshotSyncContextKey{}).(bool); committed {
		return s.DevelopmentAIAgentClientStore.SubscribeAIAgentClientEvents(ctx, principal)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return nil, nil, nil, aiAgentClientEventStoreError{cause: err}
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return nil, nil, nil, aiAgentClientEventStoreError{cause: err}
	}
	return s.DevelopmentAIAgentClientStore.SubscribeAIAgentClientEvents(ctx, principal)
}

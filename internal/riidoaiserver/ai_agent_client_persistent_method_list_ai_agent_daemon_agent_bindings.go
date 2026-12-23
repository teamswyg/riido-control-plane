package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentDaemonAgentBindings(ctx context.Context, principal AuthorizationResult, deviceID string) (AgentRuntimeBindingListResponse, error) {
	// Bootstrap includes grants and device credentials as well as runtime bindings.
	if db, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && db != nil {
		snapshot, found, err := db.loadReadProjection(ctx, agentReadBootstrap)
		if err != nil {
			return AgentRuntimeBindingListResponse{}, err
		}
		if found {
			view := NewDevelopmentAIAgentClientStore()
			if err := view.restoreAgentReadSnapshot(snapshot, agentReadBootstrap); err != nil {
				return AgentRuntimeBindingListResponse{}, err
			}
			return view.ListAIAgentDaemonAgentBindings(ctx, principal, deviceID)
		}
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AgentRuntimeBindingListResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return AgentRuntimeBindingListResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListAIAgentDaemonAgentBindings(ctx, principal, deviceID)
}

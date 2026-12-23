package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentDevices(ctx context.Context, principal AuthorizationResult) (DeviceRuntimeListResponse, error) {
	view, _, native, err := s.nativeAgentReadView(ctx, agentReadBootstrap, principal)
	if err != nil {
		return DeviceRuntimeListResponse{}, err
	}
	if view != nil {
		return view.ListAIAgentDevices(ctx, principal)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return DeviceRuntimeListResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.recoverAgentRoster(ctx, native, principal); err != nil {
		return DeviceRuntimeListResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListAIAgentDevices(ctx, principal)
}

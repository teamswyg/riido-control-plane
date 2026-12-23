package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListAIAgentDeviceDaemons(ctx context.Context, principal AuthorizationResult, deviceID string) (DeviceDaemonListResponse, error) {
	view, _, _, err := s.nativeAgentReadView(ctx, agentReadRuntime, principal)
	if err != nil {
		return DeviceDaemonListResponse{}, err
	}
	if view != nil {
		return view.ListAIAgentDeviceDaemons(ctx, principal, deviceID)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return DeviceDaemonListResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return DeviceDaemonListResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListAIAgentDeviceDaemons(ctx, principal, deviceID)
}

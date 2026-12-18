package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) GetAIAgentDeviceDaemon(ctx context.Context, principal AuthorizationResult, deviceID string) (DeviceDaemonDetailResponse, error) {
	view, _, native, err := s.nativeAgentReadView(ctx, agentReadBootstrap, principal)
	if err != nil {
		return DeviceDaemonDetailResponse{}, err
	}
	if view != nil {
		return view.GetAIAgentDeviceDaemon(ctx, principal, deviceID)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return DeviceDaemonDetailResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return DeviceDaemonDetailResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.GetAIAgentDeviceDaemon(ctx, principal, deviceID)
}

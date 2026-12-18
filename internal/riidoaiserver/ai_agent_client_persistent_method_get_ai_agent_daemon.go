package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) GetAIAgentDaemon(ctx context.Context, principal AuthorizationResult, agentID string) (DeviceDaemonDetailResponse, error) {
	view, _, native, err := s.nativeAgentReadView(ctx, agentReadBootstrap, principal)
	if err != nil {
		return DeviceDaemonDetailResponse{}, err
	}
	if view != nil {
		return view.GetAIAgentDaemon(ctx, principal, agentID)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return DeviceDaemonDetailResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return DeviceDaemonDetailResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.GetAIAgentDaemon(ctx, principal, agentID)
}

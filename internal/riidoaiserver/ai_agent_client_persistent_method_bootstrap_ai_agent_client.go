package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) BootstrapAIAgentClient(ctx context.Context, principal AuthorizationResult, clientKind ClientKind) (ClientBootstrapResponse, error) {
	view, _, native, err := s.nativeAgentReadView(ctx, agentReadBootstrap, principal)
	if err != nil {
		return ClientBootstrapResponse{}, err
	}
	if view != nil {
		return view.BootstrapAIAgentClient(ctx, principal, clientKind)
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return ClientBootstrapResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.recoverAgentRoster(ctx, native, principal); err != nil {
		return ClientBootstrapResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.BootstrapAIAgentClient(ctx, principal, clientKind)
}

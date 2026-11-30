package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListWorkspaceAssignedAgentProfiles(ctx context.Context, principal AuthorizationResult) (AssignedAgentProfileMapResponse, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return AssignedAgentProfileMapResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.forceReloadMembershipSnapshot(ctx); err != nil {
		return AssignedAgentProfileMapResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListWorkspaceAssignedAgentProfiles(ctx, principal)
}

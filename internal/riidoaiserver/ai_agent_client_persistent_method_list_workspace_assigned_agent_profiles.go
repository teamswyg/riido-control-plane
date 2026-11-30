package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListWorkspaceAssignedAgentProfiles(ctx context.Context, principal AuthorizationResult) (AssignedAgentProfileMapResponse, error) {
	if response, handled, err := s.readWorkspaceProfilesProjection(ctx, principal); handled || err != nil {
		return response, err
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AssignedAgentProfileMapResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.forceReloadMembershipSnapshot(ctx); err != nil {
		return AssignedAgentProfileMapResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListWorkspaceAssignedAgentProfiles(ctx, principal)
}

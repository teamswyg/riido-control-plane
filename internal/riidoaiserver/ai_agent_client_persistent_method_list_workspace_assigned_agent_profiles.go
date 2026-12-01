package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ListWorkspaceAssignedAgentProfiles(ctx context.Context, principal AuthorizationResult) (AssignedAgentProfileMapResponse, error) {
	if native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && native != nil {
		return s.listWorkspaceProfilesTogether(ctx, principal)
	}
	return s.listWorkspaceProfilesIndividually(ctx, principal)
}

func (s *PersistentAIAgentClientStore) listWorkspaceProfilesIndividually(ctx context.Context, principal AuthorizationResult) (AssignedAgentProfileMapResponse, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return AssignedAgentProfileMapResponse{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.forceReloadMembershipSnapshot(ctx); err != nil {
		return AssignedAgentProfileMapResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListWorkspaceAssignedAgentProfiles(ctx, principal)
}

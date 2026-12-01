package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) runWorkspaceProfileFallbackGroup(ctx context.Context, readers []workspaceProfileRead) {
	if err := s.lockOperationContext(ctx); err != nil {
		replyWorkspaceProfileError(ctx, readers, err)
		return
	}
	defer s.operationMu.Unlock()
	if err := s.forceReloadMembershipSnapshot(ctx); err != nil {
		replyWorkspaceProfileError(ctx, readers, err)
		return
	}
	for _, read := range readers {
		var response AssignedAgentProfileMapResponse
		err := s.reconcileLockedWorkspaceProfiles(read.ctx, read.principal, read.reconciler)
		if err == nil {
			response, err = s.DevelopmentAIAgentClientStore.ListWorkspaceAssignedAgentProfiles(read.ctx, read.principal)
		}
		read.result <- workspaceProfileReadResult{response: response, err: err}
	}
}

func (s *PersistentAIAgentClientStore) repairAndReadWorkspaceProfiles(ctx context.Context, principal AuthorizationResult, reader AssignmentProjectionReader) (AssignedAgentProfileMapResponse, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return AssignedAgentProfileMapResponse{}, workspaceProfileReconcileError{err}
	}
	defer s.operationMu.Unlock()
	if err := s.forceReloadMembershipSnapshot(ctx); err != nil {
		return AssignedAgentProfileMapResponse{}, workspaceProfileReconcileError{err}
	}
	if err := s.reconcileLockedWorkspaceProfiles(ctx, principal, reader); err != nil {
		return AssignedAgentProfileMapResponse{}, err
	}
	return s.DevelopmentAIAgentClientStore.ListWorkspaceAssignedAgentProfiles(ctx, principal)
}

func (s *PersistentAIAgentClientStore) reconcileLockedWorkspaceProfiles(ctx context.Context, principal AuthorizationResult, reader AssignmentProjectionReader) error {
	if reader == nil {
		return nil
	}
	changed, err := s.DevelopmentAIAgentClientStore.ReconcileAIAgentActiveThreadProjections(ctx, principal, "", reader)
	if changed && err == nil {
		err = s.saveSnapshot(ctx)
	}
	if err != nil {
		return workspaceProfileReconcileError{err}
	}
	return nil
}

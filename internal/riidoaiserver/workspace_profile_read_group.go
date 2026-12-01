package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) listWorkspaceProfilesTogether(ctx context.Context, principal AuthorizationResult) (AssignedAgentProfileMapResponse, error) {
	read := workspaceProfileRead{ctx: ctx, principal: principal, result: make(chan workspaceProfileReadResult, 1)}
	group, leader := s.workspaceProfileReads.join(read)
	if leader {
		s.runWorkspaceProfileReadGroup(ctx, group)
	}
	select {
	case result := <-read.result:
		if result.retry && ctx.Err() == nil {
			return s.listWorkspaceProfilesIndividually(ctx, principal)
		}
		return result.response, result.err
	case <-ctx.Done():
		return AssignedAgentProfileMapResponse{}, ctx.Err()
	}
}

func (s *PersistentAIAgentClientStore) runWorkspaceProfileReadGroup(ctx context.Context, group *workspaceProfileReadGroup) {
	err := s.lockOperationContext(ctx)
	if err == nil {
		defer s.operationMu.Unlock()
	}
	readers := s.workspaceProfileReads.close(group)
	if err == nil {
		err = s.forceReloadMembershipSnapshot(ctx)
	}
	for _, read := range readers {
		result := workspaceProfileReadResult{err: err, retry: err != nil && ctx.Err() != nil}
		if err == nil {
			result.response, result.err = s.DevelopmentAIAgentClientStore.ListWorkspaceAssignedAgentProfiles(read.ctx, read.principal)
		}
		read.result <- result
	}
}

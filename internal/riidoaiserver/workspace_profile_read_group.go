package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) listWorkspaceProfilesTogether(ctx context.Context, principal AuthorizationResult) (AssignedAgentProfileMapResponse, error) {
	return s.listWorkspaceProfilesWithReconcile(ctx, principal, nil)
}

func (s *PersistentAIAgentClientStore) listWorkspaceProfilesWithReconcile(ctx context.Context, principal AuthorizationResult, reconciler AssignmentProjectionReader) (AssignedAgentProfileMapResponse, error) {
	for {
		read := workspaceProfileRead{ctx: ctx, principal: principal, reconciler: reconciler, result: make(chan workspaceProfileReadResult, 1)}
		group, leader := s.workspaceProfileReads.join(read)
		if leader {
			s.runWorkspaceProfileReadGroup(ctx, group)
		}
		select {
		case result := <-read.result:
			if !result.retry || ctx.Err() != nil {
				return result.response, result.err
			}
		case <-ctx.Done():
			return AssignedAgentProfileMapResponse{}, ctx.Err()
		}
	}
}

func (s *PersistentAIAgentClientStore) runWorkspaceProfileReadGroup(ctx context.Context, group *workspaceProfileReadGroup) {
	release, err := s.workspaceProfileReads.acquire(ctx)
	readers := s.workspaceProfileReads.close(group)
	if err != nil {
		replyWorkspaceProfileError(ctx, readers, err)
		return
	}
	defer release()
	model, err := s.readWorkspaceProfileView(ctx)
	if err != nil {
		replyWorkspaceProfileError(ctx, readers, err)
		return
	}
	if model == nil {
		s.runWorkspaceProfileFallbackGroup(ctx, readers)
		return
	}
	for _, read := range readers {
		response, err := s.replyFromWorkspaceProfileView(read, model)
		read.result <- workspaceProfileReadResult{response: response, err: err}
	}
}

func replyWorkspaceProfileError(ctx context.Context, readers []workspaceProfileRead, err error) {
	for _, read := range readers {
		read.result <- workspaceProfileReadResult{err: err, retry: ctx.Err() != nil}
	}
}

package riidoaiserver

import (
	"context"
	"time"
)

func (s *PersistentAIAgentClientStore) listWorkspaceProfilesTogether(ctx context.Context, principal AuthorizationResult) (AssignedAgentProfileMapResponse, error) {
	read := workspaceProfileRead{ctx: ctx, principal: principal, result: make(chan workspaceProfileReadResult, 1)}
	group, leader := s.workspaceProfileReads.join(read)
	if leader {
		s.runWorkspaceProfileReadGroup(ctx, group)
	}
	select {
	case result := <-read.result:
		if result.retry && ctx.Err() == nil {
			return s.ListWorkspaceAssignedAgentProfiles(ctx, principal)
		}
		return result.response, result.err
	case <-ctx.Done():
		return AssignedAgentProfileMapResponse{}, ctx.Err()
	}
}

func (s *PersistentAIAgentClientStore) runWorkspaceProfileReadGroup(ctx context.Context, group *workspaceProfileReadGroup) {
	ctx, timing := withWorkspaceProfileSnapshotTiming(ctx)
	started := time.Now()
	err := s.workspaceProfileReads.loadMu.lockContext(ctx)
	recordWorkspaceProfileSnapshotStage(ctx, "read_queue_wait", time.Since(started))
	defer func() { timing.observe(ctx, err) }()
	if err == nil {
		defer s.workspaceProfileReads.loadMu.Unlock()
	}
	// Close before the storage read: callers arriving after a commit must never
	// join a transaction that could already have observed its predecessor.
	readers := s.workspaceProfileReads.close(group)
	var view *DevelopmentAIAgentClientStore
	if err == nil {
		view, err = s.workspaceProfileReadModel(ctx)
	}
	if err == nil && view == nil {
		err = s.runWorkspaceProfileRepairGroup(ctx, readers)
		return
	}
	started = time.Now()
	projectWorkspaceProfileReaders(view, readers, err, err != nil && ctx.Err() != nil)
	recordWorkspaceProfileSnapshotStage(ctx, "projection", time.Since(started))
}

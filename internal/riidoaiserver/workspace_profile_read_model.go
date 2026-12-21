package riidoaiserver

import (
	"context"
	"time"
)

func (s *PersistentAIAgentClientStore) workspaceProfileReadModel(ctx context.Context) (*DevelopmentAIAgentClientStore, error) {
	native := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	started := time.Now()
	snapshot, ok, err := native.loadReadProjection(ctx, agentReadProfiles)
	recordWorkspaceProfileSnapshotStage(ctx, "snapshot_load", time.Since(started))
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errAIAgentSnapshotConflict
	}
	view := NewDevelopmentAIAgentClientStore()
	started = time.Now()
	err = view.restoreAgentReadSnapshot(snapshot, agentReadProfiles)
	recordWorkspaceProfileSnapshotStage(ctx, "snapshot_restore", time.Since(started))
	if err != nil {
		return nil, err
	}
	// Detection happens on the private copy; only the existing writer can repair
	// and persist it. Never publish a locally repaired, uncommitted projection.
	if view.repairStaleActiveTaskThreads(s.snapshotNow().UTC()) {
		return nil, nil
	}
	return view, ctx.Err()
}

func projectWorkspaceProfileReaders(view *DevelopmentAIAgentClientStore, readers []workspaceProfileRead, err error, retry bool) {
	for _, read := range readers {
		result := workspaceProfileReadResult{err: err, retry: retry}
		if err == nil {
			result.response, result.err = view.ListWorkspaceAssignedAgentProfiles(read.ctx, read.principal)
		}
		read.result <- result
	}
}

func (s *PersistentAIAgentClientStore) runWorkspaceProfileRepairGroup(ctx context.Context, readers []workspaceProfileRead) error {
	started := time.Now()
	err := s.lockOperationContext(ctx)
	recordWorkspaceProfileSnapshotStage(ctx, "operation_wait", time.Since(started))
	if err == nil {
		defer s.operationMu.Unlock()
		err = s.forceReloadMembershipSnapshot(ctx)
	}
	projectWorkspaceProfileReaders(s.DevelopmentAIAgentClientStore, readers, err, err != nil && ctx.Err() != nil)
	return err
}

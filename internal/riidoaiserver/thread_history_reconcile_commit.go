package riidoaiserver

import (
	"context"
	"reflect"
)

// External projection reads never run inside the writer lock, including retries.
func (s *PersistentAIAgentClientStore) commitThreadHistoryRepairs(ctx context.Context, principal AuthorizationResult, taskID string, candidates []AIAgentTaskThreadRecord, version int64, repairs []threadHistoryProjectionRepair) (bool, bool, error) {
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return false, false, err
	}
	defer s.operationMu.Unlock()
	_, native := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	// Another writer advanced the local generation while we were reading
	// projections. Restart the authorized read before any full reload or save.
	if native && version < s.version {
		return false, true, nil
	}
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return false, false, err
	}
	if err := ctx.Err(); err != nil {
		return false, false, err
	}
	if version != s.version || !reflect.DeepEqual(candidates, s.reconcilableActiveTaskThreadProjectionCandidates(principal, taskID)) {
		return false, true, nil
	}
	// A rejected repair will reload and recompute outside the writer lock.
	// Publish its events only once the save has a known or possible commit.
	staged := &stagedClientEvents{}
	changed := false
	for _, repair := range repairs {
		if s.applyStagedAssignmentProjection(repair.thread, repair.projection, repair.diagnostics, staged) {
			changed = true
		}
	}
	if !changed {
		return false, false, nil
	}
	err := s.saveThreadHistorySnapshot(ctx)
	if err != nil {
		s.requireSnapshotReload()
	}
	unknown := snapshotSaveMayHaveCommitted(err)
	s.settleStagedClientEvents(staged, err == nil || unknown)
	if err != nil && !unknown && isSnapshotConflict(err) {
		if ctx.Err() != nil {
			return false, false, ctx.Err()
		}
		return false, true, nil
	}
	return err == nil, false, err
}

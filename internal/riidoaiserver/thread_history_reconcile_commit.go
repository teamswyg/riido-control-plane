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
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return false, false, err
	}
	if err := ctx.Err(); err != nil {
		return false, false, err
	}
	if version != s.version || !reflect.DeepEqual(candidates, s.reconcilableActiveTaskThreadProjectionCandidates(principal, taskID)) {
		return false, true, nil
	}
	changed := false
	for _, repair := range repairs {
		if s.applyAssignmentProjectionToTaskThread(repair.thread, repair.projection, repair.diagnostics) {
			changed = true
		}
	}
	if !changed {
		return false, false, nil
	}
	return true, false, s.saveThreadHistorySnapshot(ctx)
}

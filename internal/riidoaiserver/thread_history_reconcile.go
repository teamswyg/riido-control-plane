package riidoaiserver

import (
	"context"
	"reflect"
)

type threadHistoryProjectionRepair struct {
	thread      AIAgentTaskThreadRecord
	projection  AssignmentProjection
	diagnostics *AIAgentTaskThreadQueueDiagnostics
}

func (s *PersistentAIAgentClientStore) reconcileThreadHistoryProjections(ctx context.Context, principal AuthorizationResult, taskID string, reader AssignmentProjectionReader, inactive *threadHistoryInactiveRead) (bool, error) {
	candidates, version, err := s.threadHistoryReconcileCandidates(ctx, principal, taskID, inactive)
	if inactive != nil && inactive.ready {
		// The snapshot projection is complete and its lock is released before querying external messages.
		inactive.response, inactive.err = s.withExternalThreadMessages(ctx, principal.WorkspaceID, taskID, inactive.response, inactive.err)
	}
	if err != nil || len(candidates) == 0 {
		return false, err
	}
	repairs, err := loadThreadHistoryRepairs(ctx, reader, candidates)
	if err != nil || len(repairs) == 0 {
		return false, err
	}
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return false, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadThreadHistorySnapshot(ctx); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	changed := false
	if version == s.version && reflect.DeepEqual(candidates, s.reconcilableActiveTaskThreadProjectionCandidates(principal, taskID)) {
		for _, repair := range repairs {
			if s.applyAssignmentProjectionToTaskThread(repair.thread, repair.projection, repair.diagnostics) {
				changed = true
			}
		}
	} else {
		changed, err = s.DevelopmentAIAgentClientStore.ReconcileAIAgentActiveThreadProjections(ctx, principal, taskID, reader)
	}
	if err != nil || !changed {
		return changed, err
	}
	return true, s.saveThreadHistorySnapshot(ctx)
}

func (s *PersistentAIAgentClientStore) threadHistoryReconcileCandidates(ctx context.Context, principal AuthorizationResult, taskID string, inactive *threadHistoryInactiveRead) ([]AIAgentTaskThreadRecord, int64, error) {
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return nil, 0, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadThreadHistorySnapshot(ctx); err != nil {
		return nil, 0, err
	}
	candidates := s.reconcilableActiveTaskThreadProjectionCandidates(principal, taskID)
	// Project the same snapshot before leaving the operation queue when no repair can run.
	if len(candidates) == 0 && inactive != nil {
		if timing := threadHistoryTimingFromContext(ctx); timing != nil {
			timing.advance("thread_history")
		}
		inactive.response, inactive.err = s.DevelopmentAIAgentClientStore.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
		inactive.ready = true
	}
	return candidates, s.version, nil
}

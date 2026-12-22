package riidoaiserver

import "context"

type threadHistoryProjectionRepair struct {
	thread      AIAgentTaskThreadRecord
	projection  AssignmentProjection
	diagnostics *AIAgentTaskThreadQueueDiagnostics
}

func (s *PersistentAIAgentClientStore) reconcileThreadHistoryProjections(ctx context.Context, principal AuthorizationResult, taskID string, reader AssignmentProjectionReader, inactive *threadHistoryInactiveRead) (bool, error) {
	for range snapshotConflictAttempts {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		candidates, version, view, err := s.threadHistoryReconcileCandidates(ctx, principal, taskID, inactive)
		if inactive != nil && inactive.ready {
			inactive.response, inactive.err = s.withExternalThreadMessages(ctx, principal.WorkspaceID, taskID, inactive.response, inactive.err)
		}
		if err != nil || len(candidates) == 0 {
			return false, err
		}
		repairs, err := loadThreadHistoryRepairs(ctx, reader, candidates)
		if err != nil {
			return false, err
		}
		changed := view == nil
		if view != nil {
			for _, repair := range repairs {
				if view.applyAssignmentProjectionToTaskThread(repair.thread, repair.projection, repair.diagnostics) {
					changed = true
				}
			}
		}
		if len(repairs) == 0 || !changed {
			if view != nil && inactive != nil {
				projectInactiveThreadHistory(ctx, view, principal, taskID, inactive)
				inactive.response, inactive.err = s.withExternalThreadMessages(ctx, principal.WorkspaceID, taskID, inactive.response, inactive.err)
			}
			return false, nil
		}
		changed, retry, err := s.commitThreadHistoryRepairs(ctx, principal, taskID, candidates, version, repairs)
		if !retry {
			return changed, err
		}
	}
	return false, errAIAgentSnapshotConflict
}

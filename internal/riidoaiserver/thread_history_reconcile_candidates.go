package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) threadHistoryReconcileCandidates(ctx context.Context, principal AuthorizationResult, taskID string, inactive *threadHistoryInactiveRead) ([]AIAgentTaskThreadRecord, int64, *DevelopmentAIAgentClientStore, error) {
	kind := agentReadReconcile
	if inactive != nil || taskID != "" {
		kind = agentReadHistory
	}
	view, version, native, err := s.nativeAgentReadView(withTaskRead(ctx, taskID), kind, principal)
	if err != nil {
		return nil, 0, nil, err
	}
	if view != nil {
		candidates := view.reconcilableActiveTaskThreadProjectionCandidates(principal, taskID)
		if len(candidates) == 0 {
			projectInactiveThreadHistory(ctx, view, principal, taskID, inactive)
		}
		return candidates, version, view, nil
	}
	if err := s.lockThreadHistoryOperation(ctx); err != nil {
		return nil, 0, nil, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadAgentReadRecovery(ctx, native); err != nil {
		return nil, 0, nil, err
	}
	candidates := s.reconcilableActiveTaskThreadProjectionCandidates(principal, taskID)
	if len(candidates) == 0 {
		projectInactiveThreadHistory(ctx, s.DevelopmentAIAgentClientStore, principal, taskID, inactive)
	}
	return candidates, s.version, nil, nil
}

func projectInactiveThreadHistory(ctx context.Context, view *DevelopmentAIAgentClientStore, principal AuthorizationResult, taskID string, inactive *threadHistoryInactiveRead) {
	if inactive == nil {
		return
	}
	if timing := threadHistoryTimingFromContext(ctx); timing != nil {
		timing.advance("thread_history")
	}
	inactive.response, inactive.err = view.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
	inactive.ready = true
}

package riidoaiserver

type workspaceProfileReconcileError struct{ error }

func (e workspaceProfileReconcileError) Unwrap() error { return e.error }

func (s *PersistentAIAgentClientStore) replyFromWorkspaceProfileView(read workspaceProfileRead, model *DevelopmentAIAgentClientStore) (AssignedAgentProfileMapResponse, error) {
	if read.reconciler != nil {
		candidates := model.reconcilableActiveTaskThreadProjectionCandidates(read.principal, "")
		repairs, err := loadThreadHistoryRepairs(read.ctx, read.reconciler, candidates)
		if err != nil {
			return AssignedAgentProfileMapResponse{}, workspaceProfileReconcileError{err}
		}
		if workspaceProfileNeedsRepair(repairs) {
			return s.repairAndReadWorkspaceProfiles(read.ctx, read.principal, read.reconciler)
		}
	}
	return model.ListWorkspaceAssignedAgentProfiles(read.ctx, read.principal)
}

func workspaceProfileNeedsRepair(repairs []threadHistoryProjectionRepair) bool {
	for _, repair := range repairs {
		thread, projection := repair.thread, repair.projection
		if taskThreadHasActiveStream(thread) {
			response := activeTaskThreadProjectionResponse(thread, projection)
			if activeTaskThreadProjectionChanged(thread, response, repair.diagnostics) {
				return true
			}
		} else if projection.Assignment.State == AssignmentCompleted {
			message, metadata := assignmentProjectionTerminalResult(projection)
			if _, changed := completedTaskThreadResultResponse(thread, message, metadata); changed {
				return true
			}
		}
	}
	return false
}

package riidoaiserver

func (s *DevelopmentAIAgentClientStore) applyAssignmentProjectionToTaskThread(thread AIAgentTaskThreadRecord, projection AssignmentProjection, diagnostics *AIAgentTaskThreadQueueDiagnostics) bool {
	return s.applyStagedAssignmentProjection(thread, projection, diagnostics, nil)
}

func (s *DevelopmentAIAgentClientStore) applyStagedAssignmentProjection(thread AIAgentTaskThreadRecord, projection AssignmentProjection, diagnostics *AIAgentTaskThreadQueueDiagnostics, staged *stagedClientEvents) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if staged != nil {
		s.stagedClientEvents = staged
		defer func() { s.stagedClientEvents = nil }()
	}
	return s.applyAssignmentProjectionLocked(thread, projection, diagnostics)
}

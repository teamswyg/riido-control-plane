package riidoaiserver

func activeTaskThreadProjectionResponse(thread AIAgentTaskThreadRecord, projection AssignmentProjection) AIAgentTaskActionResponse {
	message, metadata := assignmentProjectionTerminalResult(projection)
	response := assignmentEventActionResponse(thread, projection.Assignment.State, message, metadata)
	if projection.Assignment.State == AssignmentRunning && projection.Assignment.ConfirmationReason.Valid() {
		response.WorkStatus = AgentWorkStatusWaitingForUser
		response.ConfirmationReason = string(projection.Assignment.ConfirmationReason)
	}
	response.AssignmentID = projection.Assignment.ID
	return response
}

func activeTaskThreadProjectionChanged(previous AIAgentTaskThreadRecord, response AIAgentTaskActionResponse, diagnostics *AIAgentTaskThreadQueueDiagnostics) bool {
	return previous.AssignmentID != response.AssignmentID ||
		previous.WorkStatus != response.WorkStatus ||
		previous.AssignmentState != response.AssignmentState ||
		previous.CommentKind != response.CommentKind ||
		previous.ConfirmationReason != response.ConfirmationReason ||
		!queueDiagnosticsEqual(previous.QueueDiagnostics, diagnostics)
}

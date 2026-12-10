package riidoaiserver

// Check the actual assignment, not just the conversation, which can outlive a run.
func (in cliAgentExecution) checkThread(actor string, history AIAgentTaskThreadHistoryCollectionResponse) error {
	if history.TaskID != in.TaskID {
		return ErrAuthorizationForbidden
	}
	for _, t := range history.Threads {
		if t.TaskID != in.TaskID || t.AgentID != in.AgentID {
			continue
		}
		active := t.AssignmentState == AgentAssignmentStateRunning || t.AssignmentState == AgentAssignmentStateQueued || t.AssignmentState == AgentAssignmentStateWaiting
		if in.Action == "agent-start" {
			if active || t.AssignmentState == AgentAssignmentStateStopping {
				return ErrAIAgentTaskThreadConflict
			}
			continue
		}
		if t.ThreadID != in.ThreadID {
			continue
		}
		if t.RequestedBy != actor {
			return ErrAuthorizationForbidden
		}
		if t.AssignmentID != in.AssignmentID || t.RunID != in.RunID || !active {
			return ErrAIAgentTaskThreadConflict
		}
		return nil
	}
	if in.Action == "agent-start" {
		return nil
	}
	return ErrAuthorizationForbidden
}

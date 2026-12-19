package riidoaiserver

import "fmt"

var (
	errCLIThreadInactive  = fmt.Errorf("%w: execution is no longer active", ErrAIAgentTaskThreadConflict)
	errCLIThreadContinued = fmt.Errorf("%w: execution has a follow-up", ErrAIAgentTaskThreadConflict)
)

// A completed question stays waiting in retained history after its answer starts
// another run. Link by parent, not list order or a conversation-wide timestamp.
func (in cliAgentExecution) continuedThreads(history AIAgentTaskThreadHistoryCollectionResponse) map[string]bool {
	continued := make(map[string]bool)
	for _, row := range history.Threads {
		if row.TaskID == in.TaskID && row.AgentID == in.AgentID && row.ParentThreadID != "" && row.ParentThreadID != row.ThreadID {
			continued[row.ParentThreadID] = true
		}
	}
	return continued
}

// Check the actual assignment, not just the conversation, which can outlive a run.
func (in cliAgentExecution) checkThread(actor string, history AIAgentTaskThreadHistoryCollectionResponse) error {
	if history.TaskID != in.TaskID {
		return ErrAuthorizationForbidden
	}
	continued := in.continuedThreads(history)
	for _, t := range history.Threads {
		if t.TaskID != in.TaskID || t.AgentID != in.AgentID {
			continue
		}
		active := t.AssignmentState == AgentAssignmentStateRunning || t.AssignmentState == AgentAssignmentStateQueued || t.AssignmentState == AgentAssignmentStateWaiting
		if in.Action == "agent-start" {
			if t.AssignmentState == AgentAssignmentStateWaiting && continued[t.ThreadID] {
				continue
			}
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
		if t.AssignmentID != in.AssignmentID || t.RunID != in.RunID {
			return ErrAIAgentTaskThreadConflict
		}
		if !active {
			return errCLIThreadInactive
		}
		if continued[t.ThreadID] {
			return errCLIThreadContinued
		}
		return nil
	}
	if in.Action == "agent-start" {
		return nil
	}
	return ErrAuthorizationForbidden
}

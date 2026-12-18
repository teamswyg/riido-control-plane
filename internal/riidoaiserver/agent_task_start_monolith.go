package riidoaiserver

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const agentTaskStartPath = "/internal/agent-task-starts"

// isAgentRunStartEvent is true only when the run actually started on the
// device, not when it was queued or assigned (RIID-9332).
func isAgentRunStartEvent(event TaskEvent) bool {
	return event.Type == EventAssignmentRunning || (event.Type == EventAssignmentStateUpdated && event.State == AssignmentRunning)
}

// reportAgentTaskStart lets the monolith move a not-started task to the team's
// in-progress status. The monolith decides with the requester's current task
// permission and ignores tasks already started, completed or cancelled, so
// retried run events are harmless.
func (s Server) reportAgentTaskStart(ctx context.Context, event TaskEvent) error {
	if !isAgentRunStartEvent(event) || event.CreatedBy == "" || event.WorkspaceID == "" || event.TaskID == "" {
		return nil
	}
	return s.writeMonolithReaction(ctx, http.MethodPost, agentTaskStartPath, map[string]string{
		"workspace_id":           event.WorkspaceID,
		"team_id":                event.TeamID,
		"task_id":                event.TaskID,
		"requester_principal_id": event.CreatedBy,
	})
}

// The status change is a side effect of the run. It never delays or fails the
// daemon's event acknowledgement.
func (s Server) scheduleAgentTaskStart(ctx context.Context, event TaskEvent) {
	if !s.config.AgentTaskStart || !isAgentRunStartEvent(event) {
		return
	}
	go func() {
		reportContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if err := s.reportAgentTaskStart(reportContext, event); err != nil {
			slog.WarnContext(reportContext, "agent task start status not applied", "assignment_id", event.AssignmentID, "error", err)
		}
	}()
}

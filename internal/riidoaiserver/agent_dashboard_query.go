package riidoaiserver

import (
	"time"
)

const agentDashboardPageSize = 10

// Filtering precedes counting and pagination: agent visibility grants no task access.
func buildAgentDashboard(agent AgentClientRecord, history AgentDashboardHistory, tasks map[string]AIAgentTaskContextComponent, page int, now time.Time) AgentDashboardResponse {
	zone := time.FixedZone("Asia/Seoul", 9*60*60)
	end := now.In(zone)
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, zone)
	start := time.Date(end.Year(), end.Month()-5, 1, 0, 0, 0, 0, zone)
	out := AgentDashboardResponse{SchemaVersion: SchemaVersion, AgentID: agent.AgentID, WorkStatus: string(agent.WorkStatus), Queue: []AgentDashboardTask{}, History: []AgentDashboardTask{}, Activity: []AgentDashboardDay{}, Page: page, PageSize: agentDashboardPageSize, TimeZone: zone.String(), Scope: "accessible_tasks", HistoryDurable: history.Durable, ActivityStart: start.Format("2006-01-02"), ActivityEnd: end.Format("2006-01-02")}
	completedByDay := map[string]int{}
	for _, run := range history.Runs {
		task, allowed := tasks[run.Assignment.TaskID]
		if !allowed || predatesAgent(agent, run.Assignment) {
			continue
		}
		assignment := run.Assignment
		item := AgentDashboardTask{CreatedBy: assignment.CreatedBy, AgentID: assignment.AgentID, TaskID: assignment.TaskID, AssignmentID: assignment.ID, RunID: "run-" + assignment.ID, Title: task.Title, KeyNumber: task.KeyNumber, State: string(assignment.State), Message: run.Message, ConfirmationReason: string(assignment.ConfirmationReason), QueuePosition: run.QueuePosition, QueuedAt: assignment.CreatedAt, StartedAt: run.StartedAt, EndedAt: run.EndedAt}
		if !assignment.CreatedAt.IsZero() && (out.ObservedSince == nil || assignment.CreatedAt.Before(*out.ObservedSince)) {
			at := assignment.CreatedAt
			out.ObservedSince = &at
		}
		if run.StartedAt != nil && run.EndedAt != nil && !run.EndedAt.Before(*run.StartedAt) {
			seconds := int64(run.EndedAt.Sub(*run.StartedAt).Seconds())
			item.DurationSeconds = &seconds
		}
		switch {
		case isDashboardTerminal(assignment.State):
			out.History = append(out.History, item)
			if assignment.State == AssignmentCompleted {
				out.CompletedRuns++
				if run.EndedAt != nil {
					day := run.EndedAt.In(zone).Format("2006-01-02")
					completedByDay[day]++
				}
			}
		case assignment.State == AssignmentQueued:
			if run.QueuePosition > 0 {
				out.Queue = append(out.Queue, item)
			}
		default:
			if history.UsesActiveLease && history.ActiveAssignmentID != assignment.ID {
				// Lease loss ends occupancy, but does not prove that the daemon
				// acknowledged a stop. Keep the request visible without inventing an end time.
				if assignment.State == AssignmentCancelling && !history.activeOnly {
					out.History = append(out.History, item)
				}
				continue
			}
			if run.Waiting && assignment.State != AssignmentCancelling {
				item.State = "waiting_for_user"
			}
			if out.Current == nil || item.QueuedAt.Before(out.Current.QueuedAt) {
				current := item
				out.Current = &current
			}
		}
	}
	return finishAgentDashboard(out, agent, history.activeOnly, start, end, completedByDay)
}

// Agent IDs are derived from owner and runtime (RIID-9351), so a recreated agent
// can reuse a deleted agent's ID. Runs queued before this agent existed belong
// to the deleted one. Records without a creation time keep their history.
func predatesAgent(agent AgentClientRecord, assignment Assignment) bool {
	return !agent.CreatedAt.IsZero() && !assignment.CreatedAt.IsZero() && assignment.CreatedAt.Before(agent.CreatedAt)
}

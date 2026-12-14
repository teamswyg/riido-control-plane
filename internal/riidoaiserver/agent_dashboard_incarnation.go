package riidoaiserver

import "time"

// agentDashboardIncarnationSkew tolerates clock differences between the replica
// that created the agent and the replica that queued an assignment for it.
const agentDashboardIncarnationSkew = 5 * time.Second

// dashboardRunVisibleForAgent reports whether a run belongs to the viewer workspace
// and to the agent being viewed. A recreated agent reuses the ID of a deleted agent
// with the same owner and runtime, so runs queued before the viewed agent was
// created belong to the deleted agent. Undated runs, and agents without a creation
// time, stay visible.
func dashboardRunVisibleForAgent(assignment Assignment, workspaceID string, agentCreatedAt time.Time) bool {
	if assignment.WorkspaceID != "" && assignment.WorkspaceID != workspaceID {
		return false
	}
	queuedAt := assignment.CreatedAt
	if queuedAt.IsZero() {
		// UpdatedAt never precedes creation, so an older update proves an older run.
		queuedAt = assignment.UpdatedAt
	}
	if agentCreatedAt.IsZero() || queuedAt.IsZero() {
		return true
	}
	return !queuedAt.Before(agentCreatedAt.Add(-agentDashboardIncarnationSkew))
}

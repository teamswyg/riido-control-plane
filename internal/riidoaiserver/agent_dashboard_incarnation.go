package riidoaiserver

import "time"

// agentDashboardIncarnationSkew tolerates clock differences between the replica
// that created the agent and the replica that queued an assignment for it.
const agentDashboardIncarnationSkew = 5 * time.Second

// scopeAgentDashboardRuns keeps the runs of the viewer workspace that belong to the
// agent incarnation being viewed. Agent IDs are derived from the owner and runtime, so
// an agent recreated after a delete reuses the deleted agent's ID and assignment
// history. Runs queued before the current agent was created belong to the deleted
// agent. Undated runs, and agents without a creation time, keep every run.
func scopeAgentDashboardRuns(runs []AgentDashboardRun, workspaceID string, agentCreatedAt time.Time) []AgentDashboardRun {
	scoped := make([]AgentDashboardRun, 0, len(runs))
	cutoff := agentCreatedAt.Add(-agentDashboardIncarnationSkew)
	for _, run := range runs {
		assignment := run.Assignment
		if assignment.WorkspaceID != "" && assignment.WorkspaceID != workspaceID {
			continue
		}
		if !agentCreatedAt.IsZero() && !assignment.CreatedAt.IsZero() && assignment.CreatedAt.Before(cutoff) {
			continue
		}
		scoped = append(scoped, run)
	}
	return scoped
}

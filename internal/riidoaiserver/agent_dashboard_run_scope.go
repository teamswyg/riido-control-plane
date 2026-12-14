package riidoaiserver

// scopeAgentDashboardRuns keeps the runs that belong to the agent incarnation the viewer
// opened. Agent IDs can be reused after a delete and recreate, and assignment history is
// keyed by agent ID, so runs queued before the current incarnation was created belong to
// the deleted agent. Undated runs and legacy agents without created_at are kept.
func scopeAgentDashboardRuns(runs []AgentDashboardRun, agent AgentClientRecord, workspaceID string) []AgentDashboardRun {
	scoped := make([]AgentDashboardRun, 0, len(runs))
	for _, run := range runs {
		assignment := run.Assignment
		if assignment.WorkspaceID != "" && assignment.WorkspaceID != workspaceID {
			continue
		}
		if !agent.CreatedAt.IsZero() && !assignment.CreatedAt.IsZero() && assignment.CreatedAt.Before(agent.CreatedAt) {
			continue
		}
		scoped = append(scoped, run)
	}
	return scoped
}

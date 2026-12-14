package riidoaiserver

// scopeAgentDashboardRuns keeps runs from the viewer workspace that were queued after the
// agent was created. Agents recreated before IDs became unique can share an ID with a
// deleted agent, and that agent's runs must not appear as the new agent's history.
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

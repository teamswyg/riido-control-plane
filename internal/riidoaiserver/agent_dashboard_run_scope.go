package riidoaiserver

import "time"

// agentIncarnationClockSkew tolerates small clock differences between the replica that
// created the agent and the replica that queued an assignment for it.
const agentIncarnationClockSkew = 5 * time.Second

// scopeAgentDashboardRuns keeps the runs that belong to the viewer workspace and to the
// agent incarnation the viewer opened. Assignment history is keyed by agent ID, and an ID
// can be reused after a delete and recreate, so runs queued before the current agent was
// created belong to the deleted agent. Undated runs and agents without created_at are kept.
func scopeAgentDashboardRuns(runs []AgentDashboardRun, agent AgentClientRecord, workspaceID string) []AgentDashboardRun {
	scoped := make([]AgentDashboardRun, 0, len(runs))
	createdAt := agent.CreatedAt.Add(-agentIncarnationClockSkew)
	for _, run := range runs {
		assignment := run.Assignment
		if assignment.WorkspaceID != "" && assignment.WorkspaceID != workspaceID {
			continue
		}
		if !agent.CreatedAt.IsZero() && !assignment.CreatedAt.IsZero() && assignment.CreatedAt.Before(createdAt) {
			continue
		}
		scoped = append(scoped, run)
	}
	return scoped
}

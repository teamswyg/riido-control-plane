package riidoaiserver

import (
	"context"
	"errors"
)

type dashboardBatch struct {
	ids   []string
	tasks *[]AIAgentTaskContextComponent
}

func (s Server) dashboardTasks(ctx context.Context, token string, viewer AuthorizationResult, runs []AgentDashboardRun) (map[string]AIAgentTaskContextComponent, error) {
	tasks := map[string]AIAgentTaskContextComponent{}
	seen := map[string]bool{}
	var ids []string
	for _, run := range runs {
		id := run.Assignment.TaskID
		if id != "" && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	for len(ids) > 0 {
		batch := dashboardBatch{ids: ids[:min(100, len(ids))]}
		auth, err := s.config.Authorizer.Authorize(ctx, token, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionRead, WorkspaceID: viewer.WorkspaceID, dashboard: &batch})
		if err != nil {
			return nil, errors.New("dashboard access could not be verified")
		}
		if batch.tasks == nil {
			// Older authorizers omit dashboard_tasks. Retain both per-task checks.
			for _, id := range ids {
				task, e := s.dashboardTaskForViewer(ctx, token, viewer.WorkspaceID, id)
				if errors.Is(e, ErrAuthorizationForbidden) {
					continue
				}
				if e != nil {
					return nil, e
				}
				tasks[id] = task
			}
			break
		}
		if auth.PrincipalID != viewer.PrincipalID || auth.WorkspaceID != viewer.WorkspaceID {
			return nil, errors.New("dashboard access could not be verified")
		}
		allowed := map[string]bool{}
		for _, id := range batch.ids {
			allowed[id] = true
		}
		for _, task := range *batch.tasks {
			if !allowed[task.ID] {
				return nil, errors.New("invalid dashboard task response")
			}
			delete(allowed, task.ID)
			tasks[task.ID] = task
		}
		ids = ids[len(batch.ids):]
	}
	return tasks, nil
}

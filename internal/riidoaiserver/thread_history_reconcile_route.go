package riidoaiserver

import (
	"context"
	"strings"
)

func (s Server) reconcileAIAgentThreadHistory(ctx context.Context, principal AuthorizationResult, taskID string) error {
	reader, canRead := s.assignment.(AssignmentProjectionReader)
	store, canReconcile := s.aiAgent.(interface {
		reconcileThreadHistoryProjections(context.Context, AuthorizationResult, string, AssignmentProjectionReader) (bool, error)
	})
	if task := strings.TrimSpace(taskID); canRead && canReconcile && task != "" {
		_, err := store.reconcileThreadHistoryProjections(ctx, principal, task, reader)
		return err
	}
	return s.reconcileAIAgentTaskThreadProjections(ctx, principal, taskID)
}

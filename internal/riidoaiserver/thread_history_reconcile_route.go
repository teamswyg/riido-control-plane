package riidoaiserver

import (
	"context"
	"strings"
)

type threadHistoryInactiveRead struct {
	response AIAgentTaskThreadHistoryCollectionResponse
	err      error
	ready    bool
}

func (s Server) reconcileAIAgentThreadHistory(ctx context.Context, principal AuthorizationResult, taskID string, inactive *threadHistoryInactiveRead) error {
	reader, canRead := s.assignment.(AssignmentProjectionReader)
	store, canReconcile := s.aiAgent.(interface {
		reconcileThreadHistoryProjections(context.Context, AuthorizationResult, string, AssignmentProjectionReader, *threadHistoryInactiveRead) (bool, error)
	})
	if task := strings.TrimSpace(taskID); canRead && canReconcile && task != "" {
		_, err := store.reconcileThreadHistoryProjections(ctx, principal, task, reader, inactive)
		return err
	}
	return s.reconcileAIAgentTaskThreadProjections(ctx, principal, taskID)
}

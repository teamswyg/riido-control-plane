package riidoaiserver

import (
	"context"
	"strings"
	"time"
)

func (s Server) reconcileAIAgentTaskThreadProjections(ctx context.Context, principal AuthorizationResult, taskID string) error {
	return s.reconcileAIAgentThreadProjections(ctx, principal, taskID, false)
}

func (s Server) reconcileAIAgentThreadProjections(ctx context.Context, principal AuthorizationResult, taskID string, workspaceProfiles bool) error {
	reader, ok := s.assignment.(AssignmentProjectionReader)
	if !ok {
		return nil
	}
	reconciler, ok := s.aiAgent.(AIAgentTaskThreadProjectionReconciler)
	if !ok {
		return nil
	}
	globalKey := ""
	if strings.TrimSpace(taskID) == "" {
		key, ok := s.aiAgentGlobalReconcile.reserve(principal, time.Now())
		if !ok {
			return nil
		}
		globalKey = key
	}
	reconcile := reconciler.ReconcileAIAgentActiveThreadProjections
	if projected, ok := s.aiAgent.(interface {
		reconcileWorkspaceProfiles(context.Context, AuthorizationResult, AssignmentProjectionReader) (bool, error)
	}); workspaceProfiles && ok {
		reconcile = func(ctx context.Context, principal AuthorizationResult, _ string, reader AssignmentProjectionReader) (bool, error) {
			return projected.reconcileWorkspaceProfiles(ctx, principal, reader)
		}
	}
	_, err := reconcile(ctx, principal, taskID, reader)
	if err != nil {
		s.aiAgentGlobalReconcile.forget(globalKey)
	}
	return err
}

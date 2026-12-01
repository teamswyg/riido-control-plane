package riidoaiserver

import (
	"context"
	"time"
)

func (s *PersistentAIAgentClientStore) CreateAIAgentTaskAgentAssignment(ctx context.Context, principal AuthorizationResult, taskID string, req AssignAIAgentTaskRequest) (response AIAgentTaskActionResponse, err error) {
	started := time.Now()
	var lockWait time.Duration
	defer func() { logTaskAgentPublicationTiming(ctx, started, lockWait, err) }()
	err = s.operationMu.lockContext(ctx)
	lockWait = time.Since(started)
	if err != nil {
		return response, withFailureStage("publication_lock", err)
	}
	defer s.operationMu.Unlock()
	return s.mutateTaskAgentMembership(ctx, taskID, req.AgentID, req.membershipPublicationGeneration, nil, true, func() (AIAgentTaskActionResponse, error) {
		return s.DevelopmentAIAgentClientStore.CreateAIAgentTaskAgentAssignment(ctx, principal, taskID, req)
	})
}

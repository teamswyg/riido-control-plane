package riidoaiserver

import (
	"context"
	"time"

	"github.com/teamswyg/riido-contracts/assignment"
)

func (s *PersistentAIAgentClientStore) RecordAIAgentAssignmentEvent(ctx context.Context, agentID string, req AgentEventRequest, event TaskEvent) (err error) {
	timing := newAgentProjectionTiming(req, event)
	defer func() { timing.finish(ctx, err != nil) }()
	// Recovery is already durable in the assignment journal. Reuse the no-op's
	// validation/cancellation path without accessing a snapshot or operation lock.
	if assignment.RecoveryContextFromMetadata(event.Metadata) != nil {
		return s.DevelopmentAIAgentClientStore.RecordAIAgentAssignmentEvent(ctx, agentID, req, event)
	}
	err = s.operationMu.lockContext(ctx)
	timing.lock = time.Since(timing.started).Milliseconds()
	if err != nil {
		return err
	}
	defer s.operationMu.Unlock()
	if err = measureProjectionPhase(&timing.reload, func() error { return s.reloadSnapshot(ctx) }); err != nil {
		return err
	}
	// Subscribers see the projection once its save commits, or may have committed
	// (a lost response); a rejected save discards it so the retry delivers once.
	attemptCtx, staged := withStagedClientEvents(ctx)
	projected := false
	defer func() {
		if err != nil {
			s.requireSnapshotReload()
		}
		s.settleStagedClientEvents(staged, err == nil || (projected && !isSnapshotConflict(err)))
	}()
	if err = measureProjectionPhase(&timing.projection, func() error {
		return s.DevelopmentAIAgentClientStore.RecordAIAgentAssignmentEvent(attemptCtx, agentID, req, event)
	}); err != nil {
		return err
	}
	projected = true
	return measureProjectionPhase(&timing.save, func() error { return s.saveSnapshot(withCommentThreadLinkReader(ctx)) })
}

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
	// Another replica's write rejects this save with a known conflict; reapply the
	// event to the committed state, since some callers (heartbeat expiry) do not
	// retry. Subscribers see an attempt only once its save committed or may have.
	return retryOnSnapshotConflict(func() error {
		if err := measureProjectionPhase(&timing.reload, func() error { return s.reloadSnapshot(ctx) }); err != nil {
			return err
		}
		attemptCtx, staged := withStagedClientEvents(ctx)
		stepErr := measureProjectionPhase(&timing.projection, func() error {
			return s.DevelopmentAIAgentClientStore.RecordAIAgentAssignmentEvent(attemptCtx, agentID, req, event)
		})
		if stepErr == nil {
			stepErr = measureProjectionPhase(&timing.save, func() error { return s.saveSnapshot(withCommentThreadLinkReader(ctx)) })
		}
		if stepErr != nil {
			s.requireSnapshotReload()
		}
		s.settleStagedClientEvents(staged, stepErr == nil || snapshotSaveMayHaveCommitted(stepErr))
		return stepErr
	})
}

package riidoaiserver

import (
	"context"
	"time"
)

func (s *PersistentAIAgentClientStore) lockThreadHistoryOperation(ctx context.Context) error {
	timing := threadHistoryTimingFromContext(ctx)
	if timing == nil {
		return s.lockOperationContext(ctx)
	}
	start := time.Now()
	err := s.lockOperationContext(ctx)
	timing.operationWait += time.Since(start)
	return err
}

func (s *PersistentAIAgentClientStore) reloadThreadHistorySnapshot(ctx context.Context) error {
	timing := threadHistoryTimingFromContext(ctx)
	if timing == nil {
		return s.reloadSnapshot(ctx)
	}
	start := time.Now()
	err := s.reloadSnapshot(ctx)
	timing.snapshotReload += time.Since(start)
	return err
}

func (s *PersistentAIAgentClientStore) saveThreadHistorySnapshot(ctx context.Context) error {
	timing := threadHistoryTimingFromContext(ctx)
	if timing == nil {
		return s.saveSnapshot(ctx)
	}
	start := time.Now()
	err := s.saveSnapshot(ctx)
	timing.snapshotSave += time.Since(start)
	return err
}

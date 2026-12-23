package riidoaiserver

import (
	"context"
	"time"
)

func (s *PersistentAIAgentClientStore) reloadSnapshot(ctx context.Context) error {
	if s == nil || s.snapshotStore == nil || s.DevelopmentAIAgentClientStore == nil {
		return nil
	}
	s.snapshotReloadMu.Lock()
	if !s.snapshotReloadRequired && !s.shouldReloadSnapshotLocked() {
		s.snapshotReloadMu.Unlock()
		return nil
	}
	loadStarted := time.Now()
	readCtx := ctx
	if native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok {
		readCtx = context.WithValue(ctx, taskReadKey{}, native.writerHistory())
	}
	snapshot, ok, err := s.snapshotStore.LoadAIAgentClientSnapshot(withClientCacheRestore(readCtx))
	recordWorkspaceProfileSnapshotStage(ctx, "snapshot_load", time.Since(loadStarted))
	if err != nil || !ok {
		if err == nil && s.snapshotReloadRequired {
			err = errAIAgentSnapshotConflict
		}
		s.snapshotReloadMu.Unlock()
		return err
	}
	s.version = snapshot.Version
	restoreStarted := time.Now()
	restoreErr := s.restoreSnapshotWithSubscriberMode(snapshot, true, copyReadThread)
	recordWorkspaceProfileSnapshotStage(ctx, "snapshot_restore", time.Since(restoreStarted))
	if err := restoreErr; err != nil {
		s.snapshotReloadMu.Unlock()
		return err
	}
	repaired := s.repairStaleActiveTaskThreads(s.snapshotNow().UTC())
	s.snapshotReloadRequired = false
	s.snapshotLastReloadAt = s.snapshotNow()
	s.snapshotReloadMu.Unlock()
	if repaired {
		return s.saveSnapshot(ctx)
	}
	return nil
}

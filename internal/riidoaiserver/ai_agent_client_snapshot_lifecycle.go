package riidoaiserver

import (
	"context"
	"errors"
	"time"
)

func OpenPersistentAIAgentClientStore(ctx context.Context, base *DevelopmentAIAgentClientStore, snapshotStore AIAgentClientSnapshotStore) (*PersistentAIAgentClientStore, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if base == nil {
		base = NewDevelopmentAIAgentClientStore()
	}
	if snapshotStore == nil {
		return nil, errors.New("riidoaiserver: ai agent client snapshot store is required")
	}
	store := &PersistentAIAgentClientStore{
		DevelopmentAIAgentClientStore: base,
		snapshotStore:                 snapshotStore,
		snapshotReloadInterval:        defaultAIAgentClientSnapshotReloadInterval,
		snapshotHeartbeatSaveInterval: defaultAIAgentClientHeartbeatSnapshotSaveInterval,
		snapshotClock:                 time.Now,
	}
	if snapshot, ok, err := snapshotStore.LoadAIAgentClientSnapshot(withClientCacheRestore(ctx)); err != nil {
		return nil, err
	} else if ok {
		if err := base.restoreSnapshot(snapshot); err != nil {
			return nil, err
		}
		profilePruned := base.pruneUnexpectedDaemonProfiles("snapshot_restore")
		repaired := base.repairStaleActiveTaskThreads(store.snapshotNow().UTC())
		store.version = snapshot.Version
		store.markSnapshotObserved(snapshot.SavedAt)
		if repaired || profilePruned {
			return store, store.saveSnapshot(ctx)
		}
		return store, nil
	}
	if err := store.saveSnapshot(ctx); err != nil {
		return nil, err
	}
	return store, nil
}

func (s *PersistentAIAgentClientStore) saveSnapshot(ctx context.Context) error {
	if s == nil || s.snapshotStore == nil || s.DevelopmentAIAgentClientStore == nil {
		return nil
	}
	s.snapshotReloadMu.Lock()
	required := s.snapshotReloadRequired
	s.snapshotReloadMu.Unlock()
	if required {
		return errAIAgentSnapshotConflict
	}
	snapshot, err := s.snapshot(s.snapshotNow().UTC())
	if err != nil {
		return err
	}
	snapshot.ExpectedVersion = s.version
	snapshot.Version = s.version + 1
	ctx = context.WithValue(ctx, taskAgentPreserveMembershipContextKey{}, true)
	if err := s.snapshotStore.SaveAIAgentClientSnapshot(ctx, snapshot); err != nil {
		if errors.Is(err, errTaskAgentSnapshotChanged) || errors.Is(err, errAIAgentSnapshotConflict) {
			s.snapshotReloadMu.Lock()
			s.snapshotReloadRequired = true
			s.snapshotReloadMu.Unlock()
		}
		return err
	}
	s.version = snapshot.Version
	s.markSnapshotObserved(snapshot.SavedAt)
	return nil
}

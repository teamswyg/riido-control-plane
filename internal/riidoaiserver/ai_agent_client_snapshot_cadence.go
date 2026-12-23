package riidoaiserver

import (
	"errors"
	"time"
)

func (s *PersistentAIAgentClientStore) ConfigureSnapshotCadence(reloadInterval, heartbeatSaveInterval time.Duration) error {
	if s == nil {
		return nil
	}
	if reloadInterval < 0 {
		return errors.New("riidoaiserver: AI Agent client snapshot reload interval must not be negative")
	}
	if heartbeatSaveInterval < 0 {
		return errors.New("riidoaiserver: AI Agent client heartbeat snapshot save interval must not be negative")
	}
	s.snapshotReloadMu.Lock()
	defer s.snapshotReloadMu.Unlock()
	if reloadInterval > 0 {
		s.snapshotReloadInterval = reloadInterval
	}
	if heartbeatSaveInterval > 0 {
		s.snapshotHeartbeatSaveInterval = heartbeatSaveInterval
	}
	return nil
}

func (s *PersistentAIAgentClientStore) shouldSaveHeartbeatSnapshot() bool {
	if s == nil {
		return true
	}
	s.snapshotReloadMu.Lock()
	defer s.snapshotReloadMu.Unlock()
	if s.snapshotHeartbeatSaveInterval <= 0 || s.snapshotLastSavedAt.IsZero() {
		return true
	}
	return !s.snapshotNow().Before(s.snapshotLastSavedAt.Add(s.snapshotHeartbeatSaveInterval))
}

func (s *PersistentAIAgentClientStore) shouldReloadSnapshotLocked() bool {
	if s.snapshotReloadInterval <= 0 || s.snapshotLastReloadAt.IsZero() {
		return true
	}
	return !s.snapshotNow().Before(s.snapshotLastReloadAt.Add(s.snapshotReloadInterval))
}

func (s *PersistentAIAgentClientStore) markSnapshotObserved(savedAt time.Time) {
	if s == nil {
		return
	}
	s.snapshotReloadMu.Lock()
	defer s.snapshotReloadMu.Unlock()
	now := s.snapshotNow()
	s.snapshotLastReloadAt = now
	if !savedAt.IsZero() {
		s.snapshotLastSavedAt = savedAt.UTC()
		return
	}
	s.snapshotLastSavedAt = now
}

func (s *PersistentAIAgentClientStore) snapshotNow() time.Time {
	if s != nil && s.snapshotClock != nil {
		return s.snapshotClock()
	}
	return time.Now()
}

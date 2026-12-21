package riidoaiserver

import "errors"

const snapshotConflictAttempts = 3

// retryOnSnapshotConflict reruns a reload-apply-save step after another replica
// advanced the snapshot. The failed save marks a reload, so the next attempt
// applies the same change to the committed state instead of a stale cache.
func retryOnSnapshotConflict(step func() error) error {
	for attempt := 1; ; attempt++ {
		err := step()
		if err == nil || attempt == snapshotConflictAttempts ||
			(!errors.Is(err, errTaskAgentSnapshotChanged) && !errors.Is(err, errAIAgentSnapshotConflict)) {
			return err
		}
	}
}

// requireSnapshotReload discards a projection whose save failed for any reason,
// so the next operation starts from the committed snapshot.
func (s *PersistentAIAgentClientStore) requireSnapshotReload() {
	s.snapshotReloadMu.Lock()
	s.snapshotReloadRequired = true
	s.snapshotReloadMu.Unlock()
}

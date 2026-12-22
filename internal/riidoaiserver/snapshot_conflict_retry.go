package riidoaiserver

import "errors"

const snapshotConflictAttempts = 3

// retryOnSnapshotConflict reruns a reload-apply-save step after another replica
// advanced the snapshot. The failed save marks a reload, so the next attempt
// applies the same change to the committed state instead of a stale cache.
func retryOnSnapshotConflict(step func() error) error {
	for attempt := 1; ; attempt++ {
		err := step()
		if err == nil || attempt == snapshotConflictAttempts || !isSnapshotConflict(err) {
			return err
		}
	}
}

// isSnapshotConflict reports a save that certainly did not commit. Any other
// failure, such as a lost commit response, may have committed.
func isSnapshotConflict(err error) bool {
	return errors.Is(err, errTaskAgentSnapshotChanged) || errors.Is(err, errAIAgentSnapshotConflict) || errors.Is(err, ErrAIAgentMembershipChanged)
}

// requireSnapshotReload discards a projection whose save failed for any reason,
// so the next operation starts from the committed snapshot.
func (s *PersistentAIAgentClientStore) requireSnapshotReload() {
	s.snapshotReloadMu.Lock()
	s.snapshotReloadRequired = true
	s.snapshotReloadMu.Unlock()
}

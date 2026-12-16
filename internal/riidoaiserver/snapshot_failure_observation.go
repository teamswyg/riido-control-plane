package riidoaiserver

import "errors"

// Only emit known storage failure categories, never the error or an arbitrary stage.
func boundedSnapshotFailureType(err error) string {
	switch {
	case errors.Is(err, errSnapshotItemBudget):
		return "snapshot_item_budget"
	case errors.Is(err, errAIAgentSnapshotConflict):
		return "snapshot_conflict"
	case errors.Is(err, errTaskAgentSnapshotChanged), errors.Is(err, ErrAIAgentMembershipChanged):
		return "membership_changed"
	}
	_, stage := failureStages(err)
	switch stage {
	case "owned_save_read", "owned_save_enrollment", "owned_save_connection", "owned_save_onboarding", "owned_save_encode", "owned_save_chunks":
		return stage
	}
	return "unknown"
}

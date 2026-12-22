package riidoaiserver

import (
	"context"
	"errors"
	"time"

	"github.com/teamswyg/riido-contracts/assignment"
)

// Select only the assignment behind the authorized thread. The daemon remains
// the authority for its retained device/runtime/workdir/session binding.
// Return the prior execution timestamp so shared-thread projection timestamps
// cannot cause already supplied peer context to be replayed.
func (s Server) planThreadNativeResume(ctx context.Context, principal AuthorizationResult, thread AIAgentTaskThreadRecord, req *AssignRequest, agentOwnerPrincipalID string) (time.Time, bool, error) {
	if thread.AssignmentID == "" || isNonDurableAssignmentID(thread.AssignmentID) || !nativeFollowupProvider(req.RuntimeProvider) {
		return time.Time{}, false, nil
	}
	reader, ok := s.assignment.(AssignmentProjectionReader)
	if !ok {
		return time.Time{}, false, assignmentDependencyFailure(errors.New("follow-up assignment source unavailable"))
	}
	projection, found, err := reader.LoadAssignmentProjection(ctx, thread.AssignmentID)
	if err != nil {
		return time.Time{}, false, assignmentDependencyFailure(err)
	}
	if !found {
		return time.Time{}, false, errNativeSessionUnavailable
	}
	previous := projection.Assignment
	if !isTerminal(previous.State) {
		return time.Time{}, false, nil
	}
	if previous.ID != thread.AssignmentID || previous.TaskID != thread.TaskID || previous.AgentID != thread.AgentID || previous.WorkspaceID != principal.WorkspaceID || previous.WorkspaceID != req.WorkspaceID {
		return time.Time{}, false, ErrAuthorizationForbidden
	}
	restart := previousFailedAtProviderLogin(projection)
	if restart && previous.CreatedBy != principal.PrincipalID {
		return time.Time{}, false, ErrAuthorizationForbidden
	}
	resumeID := assignment.ResumeSessionIDForAssignment(previous)
	if resumeID == "" && !restart {
		return time.Time{}, false, errNativeSessionUnavailable
	}
	worktreeChanged := previous.Worktree != nil && !sameNativeFollowupWorktree(previous.Worktree, req.Worktree)
	if previous.AgentID != req.AgentID || previous.RuntimeProvider != req.RuntimeProvider || previous.ModelID != req.ModelID || worktreeChanged {
		return time.Time{}, false, errNativeSessionConfigurationMismatch
	}
	if err := s.validateFollowupRuntimeBinding(thread, *req, agentOwnerPrincipalID); err != nil {
		return time.Time{}, false, err
	}
	// Task context can discover a repository after a run starts, for example
	// when the Agent opens a PR. Keep the worktree bound to the native session.
	req.Worktree = cloneAssignmentWorktree(previous.Worktree)
	if restart {
		req.ResumeSessionID = ""
		req.RequestID = workspaceRetryRequestPrefix + sha256Hex([]byte(previous.ID))
		return time.Time{}, true, nil
	}
	req.ResumeSessionID = resumeID
	if previous.State != AssignmentCompleted {
		return time.Time{}, false, nil // Delivery of the failed/interrupted input is unconfirmed.
	}
	return previous.CreatedAt, false, nil
}

package riidoaiserver

import (
	"context"
	"strings"
	"time"
)

// Thread messages compose the full conversation prompt when a login failure
// requires a fresh run instead of a native resume.
func (s Server) applyThreadNativeResume(ctx context.Context, principal AuthorizationResult, thread AIAgentTaskThreadRecord, req *AssignRequest, agentOwnerPrincipalID string) (time.Time, error) {
	since, _, err := s.planThreadNativeResume(ctx, principal, thread, req, agentOwnerPrincipalID)
	return since, err
}

// An initial run rejected at provider login may pin an unusable session.
// Never discard the earlier session of a resumed run that fails at login.
func previousFailedAtProviderLogin(projection AssignmentProjection) bool {
	previous := projection.Assignment
	if previous.State != AssignmentFailed || strings.TrimSpace(previous.ResumeSessionID) != "" {
		return false
	}
	message, metadata := assignmentProjectionTerminalResult(projection)
	if clientVisibleProviderAuthCategory(metadata) {
		return true
	}
	if _, auth := clientVisibleProviderAuthMessage(message); auth {
		return true
	}
	// Older daemons report login guidance without a dedicated failure category.
	normalized := strings.ToLower(message)
	for _, marker := range []string{"not logged in", "please run /login", "claude auth login"} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

func nativeFollowupProvider(provider string) bool {
	return provider == "codex" || provider == "claude" || provider == "cursor"
}

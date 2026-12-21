package riidoaiserver

import (
	"context"
	"strings"
	"time"
)

// applyThreadNativeResume keeps the thread-message contract: a follow-up after
// a provider login failure leaves ResumeSessionID empty so the caller composes
// a fresh prompt with the thread context.
func (s Server) applyThreadNativeResume(ctx context.Context, principal AuthorizationResult, thread AIAgentTaskThreadRecord, req *AssignRequest, agentOwnerPrincipalID string) (time.Time, error) {
	since, _, err := s.planThreadNativeResume(ctx, principal, thread, req, agentOwnerPrincipalID)
	return since, err
}

// A provider that stopped at login never ran a model turn, so the session it
// opened holds no task history and the provider may not recognise it again.
// planThreadNativeResume then reports restart=true: the follow-up starts a
// fresh run in the same thread instead of resuming or forcing a new comment.
// Only a run that started without a resume ID qualifies: a resumed run that
// failed at login still owns the earlier, valid session.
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
	return providerLoginRequiredMessage(message)
}

// providerLoginRequiredMessage recognises the login-required guidance of
// daemons that do not yet report the provider_authentication category.
func providerLoginRequiredMessage(message string) bool {
	normalized := strings.ToLower(message)
	for _, marker := range []string{"not logged in", "please run /login", "auth login"} {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

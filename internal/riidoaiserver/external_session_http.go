package riidoaiserver

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
)

const externalSessionTicketPrefix = "riido_cli_session_v1_"
const externalSessionPath = "/v1/cli/session-leases"

type SessionWriteTarget struct {
	WorkspaceID    string `json:"workspace_id"`
	TaskID         string `json:"task_id"`
	ThreadID       string `json:"thread_id"`
	Action         string `json:"action"`
	IdempotencyKey string `json:"idempotency_key"`
	LeaseID        string `json:"lease_id"`
}

func (t SessionWriteTarget) request() externalSessionRequest {
	return externalSessionRequest{externalSessionOperation(t.Action), t.IdempotencyKey, t.LeaseID}
}
func (t SessionWriteTarget) digest() string {
	return externalSessionDigest(t.WorkspaceID, t.TaskID, t.ThreadID, t.Action, t.IdempotencyKey, t.LeaseID)
}

type SessionWriteAuthorizer interface {
	AuthorizeSessionWrite(context.Context, string, SessionWriteTarget) (string, error)
}

func hasExternalSessionCredential(r *http.Request) bool {
	for _, h := range []string{"Authorization", aiAgentTokenHeader} {
		for _, v := range r.Header.Values(h) {
			if strings.Contains(v, externalSessionTicketPrefix) {
				return true
			}
		}
	}
	return false
}

func (s Server) handleExternalSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost || r.RequestURI != externalSessionPath || r.URL.Path != externalSessionPath || r.URL.RawPath != "" || r.Header.Get("Origin") != "" || r.Header.Get("Upgrade") != "" || len(r.Header.Values(deviceIDHeader))+len(r.Header.Values(deviceSecretHeader))+len(r.Header.Values(aiAgentTokenHeader)) != 0 {
		writeError(w, 403, "forbidden")
		return
	}
	h := r.Header.Values("Authorization")
	if len(h) != 1 || !strings.HasPrefix(h[0], "Bearer "+externalSessionTicketPrefix) {
		writeUnauthorized(w)
		return
	}
	token := strings.TrimPrefix(h[0], "Bearer ")
	part := strings.TrimPrefix(token, externalSessionTicketPrefix)
	random, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil || len(random) != 32 || base64.RawURLEncoding.EncodeToString(random) != part {
		writeUnauthorized(w)
		return
	}
	var target SessionWriteTarget
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if err := decodeJSON(r, &target); err != nil || !target.request().valid() || !cliInstallationID(target.WorkspaceID) || !cliInstallationID(target.TaskID) || !cliInstallationID(target.ThreadID) {
		writeError(w, 400, "invalid session request")
		return
	}
	writer, ok := s.assignment.(externalSessionWriter)
	if !ok || s.aiAgent == nil || s.config.SessionWriteAuthorizer == nil {
		writeError(w, 503, "session service unavailable")
		return
	}
	authorize := func() (AuthorizationResult, bool) {
		actor, err := s.config.SessionWriteAuthorizer.AuthorizeSessionWrite(r.Context(), token, target)
		if err != nil || !cliInstallationID(actor) {
			if errors.Is(err, ErrAuthorizationForbidden) || err == nil {
				writeError(w, 403, "forbidden")
			} else {
				writeError(w, 503, "session authorization unavailable")
			}
			return AuthorizationResult{}, false
		}
		return AuthorizationResult{PrincipalID: actor, WorkspaceID: target.WorkspaceID}, true
	}
	p, ok := authorize()
	if !ok {
		return
	}
	history, err := s.aiAgent.ListAIAgentTaskThreadHistory(r.Context(), p, target.TaskID)
	if err != nil {
		writeError(w, 503, "thread history unavailable")
		return
	}
	thread, err := selectAIAgentHistoryThreadForFollowup(history, target.TaskID, target.ThreadID)
	if err != nil {
		writeError(w, 404, "thread not found")
		return
	}
	// Do not assume that reading thread history completed within the ticket's TTL.
	live, ok := authorize()
	if !ok {
		return
	}
	if live.PrincipalID != p.PrincipalID {
		writeError(w, 403, "forbidden")
		return
	}
	result, err := writer.changeExternalSession(r.Context(), live, thread, target.request())
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, result)
	case errors.Is(err, ErrAuthorizationForbidden):
		writeError(w, 403, "forbidden")
	case errors.Is(err, errExternalSessionLost):
		writeError(w, 409, "LEASE_LOST")
	case errors.Is(err, errExternalSessionRequestConflict):
		writeError(w, 409, "IDEMPOTENCY_KEY_REUSED")
	case isNativeSessionConflict(err), errors.Is(err, ErrAIAgentMembershipChanged):
		writeError(w, 409, "SESSION_CONFLICT")
	default:
		writeError(w, 503, "session write unavailable")
	}
}

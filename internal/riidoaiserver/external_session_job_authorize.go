package riidoaiserver

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
)

func (s Server) externalJobRequest(w http.ResponseWriter, r *http.Request) (string, string, *SessionWriteTarget) {
	if r.URL.Path == externalJobLookupPath {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		presented := sha256.Sum256([]byte(token))
		if !ok || s.config.CLIJobReadTokenHash == [32]byte{} || subtle.ConstantTimeCompare(presented[:], s.config.CLIJobReadTokenHash[:]) != 1 {
			writeUnauthorized(w)
			return "", "", nil
		}
		var q struct {
			Actor string `json:"actor_id"`
			ID    string `json:"job_id"`
		}
		if decodeJSON(r, &q) != nil || !cliInstallationID(q.Actor) || !validExternalSessionJobID(q.ID) {
			writeError(w, http.StatusBadRequest, "invalid job")
			return "", "", nil
		}
		return q.Actor, q.ID, nil
	}
	if s.config.SessionWriteAuthorizer == nil {
		writeError(w, http.StatusServiceUnavailable, "session authorization unavailable")
		return "", "", nil
	}
	if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer "+externalSessionTicketPrefix) {
		writeUnauthorized(w)
		return "", "", nil
	}
	var target SessionWriteTarget
	if decodeJSON(r, &target) != nil || target.Action != "job-cancel" || !validExternalSessionJobID(target.IdempotencyKey) || target.LeaseID != "" || !cliInstallationID(target.WorkspaceID) || !cliInstallationID(target.TaskID) || !cliInstallationID(target.ThreadID) {
		writeError(w, http.StatusBadRequest, "invalid cancellation")
		return "", "", nil
	}
	principal, err := s.config.SessionWriteAuthorizer.AuthorizeSessionWrite(r.Context(), strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), target)
	if errors.Is(err, ErrAuthorizationForbidden) || err == nil && !cliInstallationID(principal) {
		writeError(w, http.StatusForbidden, "forbidden")
		return "", "", nil
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "session authorization unavailable")
		return "", "", nil
	}
	return principal, target.IdempotencyKey, &target
}

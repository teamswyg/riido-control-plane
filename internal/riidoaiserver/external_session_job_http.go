package riidoaiserver

import (
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"net/http"
	"strings"
)

const externalJobLookupPath = "/internal/cli/job-status"
const externalJobCancelPath = "/v1/cli/job-cancel"

func (s Server) handleExternalJob(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	headers := r.Header.Values("Authorization")
	path := r.URL.Path
	if r.Method != "POST" || (path != externalJobLookupPath && path != externalJobCancelPath) || r.RequestURI != path || r.URL.RawPath != "" || r.Header.Get("Origin") != "" || r.Header.Get("Upgrade") != "" || len(headers) != 1 || len(r.Header.Values(deviceIDHeader))+len(r.Header.Values(deviceSecretHeader))+len(r.Header.Values(aiAgentTokenHeader)) != 0 {
		writeError(w, 403, "forbidden")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	store, ok := s.assignment.(externalJobAccess)
	if !ok {
		writeError(w, 503, "job store unavailable")
		return
	}
	var actor, id string
	var cancel *SessionWriteTarget
	if path == externalJobLookupPath {
		token, ok := strings.CutPrefix(headers[0], "Bearer ")
		presented := sha256.Sum256([]byte(token))
		if !ok || s.config.CLIJobReadTokenHash == [32]byte{} || subtle.ConstantTimeCompare(presented[:], s.config.CLIJobReadTokenHash[:]) != 1 {
			writeUnauthorized(w)
			return
		}
		var q struct {
			Actor string `json:"actor_id"`
			ID    string `json:"job_id"`
		}
		if decodeJSON(r, &q) != nil || !cliInstallationID(q.Actor) || !validExternalSessionJobID(q.ID) {
			writeError(w, 400, "invalid job")
			return
		}
		actor, id = q.Actor, q.ID
	} else {
		if s.config.SessionWriteAuthorizer == nil {
			writeError(w, 503, "session authorization unavailable")
			return
		}
		if !strings.HasPrefix(headers[0], "Bearer "+externalSessionTicketPrefix) {
			writeUnauthorized(w)
			return
		}
		var target SessionWriteTarget
		if decodeJSON(r, &target) != nil || target.Action != "job-cancel" || !validExternalSessionJobID(target.IdempotencyKey) || target.LeaseID != "" || !cliInstallationID(target.WorkspaceID) || !cliInstallationID(target.TaskID) || !cliInstallationID(target.ThreadID) {
			writeError(w, 400, "invalid cancellation")
			return
		}
		principal, err := s.config.SessionWriteAuthorizer.AuthorizeSessionWrite(r.Context(), strings.TrimPrefix(headers[0], "Bearer "), target)
		if errors.Is(err, ErrAuthorizationForbidden) || err == nil && !cliInstallationID(principal) {
			writeError(w, 403, "forbidden")
			return
		}
		if err != nil {
			writeError(w, 503, "session authorization unavailable")
			return
		}
		actor, id, cancel = principal, target.IdempotencyKey, &target
	}
	status, err := store.accessExternalJob(r.Context(), actor, id, cancel)
	switch {
	case err == nil:
		writeJSON(w, 200, status)
	case errors.Is(err, errExternalJobMissing):
		writeError(w, 404, "job not found")
	case errors.Is(err, errExternalJobStarted):
		writeError(w, 409, "job already started")
	default:
		writeError(w, 503, "job store unavailable")
	}
}

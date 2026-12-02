package riidoaiserver

import (
	"errors"
	"net/http"
)

const (
	externalJobLookupPath = "/internal/cli/job-status"
	externalJobCancelPath = "/v1/cli/job-cancel"
)

func (s Server) handleExternalJob(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	headers := r.Header.Values("Authorization")
	path := r.URL.Path
	if r.Method != http.MethodPost || (path != externalJobLookupPath && path != externalJobCancelPath) || r.RequestURI != path || r.URL.RawPath != "" || r.Header.Get("Origin") != "" || r.Header.Get("Upgrade") != "" || len(headers) != 1 || len(r.Header.Values(deviceIDHeader))+len(r.Header.Values(deviceSecretHeader))+len(r.Header.Values(aiAgentTokenHeader)) != 0 {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	store, ok := s.assignment.(externalJobAccess)
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "job store unavailable")
		return
	}
	actor, id, cancel := s.externalJobRequest(w, r)
	if actor == "" {
		return
	}
	status, err := store.accessExternalJob(r.Context(), actor, id, cancel)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, status)
	case errors.Is(err, errExternalJobMissing):
		writeError(w, http.StatusNotFound, "job not found")
	case errors.Is(err, errExternalJobStarted):
		writeError(w, http.StatusConflict, "job already started")
	default:
		writeError(w, http.StatusServiceUnavailable, "job store unavailable")
	}
}

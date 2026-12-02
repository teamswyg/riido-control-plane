package riidoaiserver

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

func (s Server) handleRunRead(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	headers := r.Header.Values("Authorization")
	if r.Method != http.MethodPost || r.RequestURI != "/internal/cli/run-record" || r.URL.RawPath != "" || r.Header.Get("Origin") != "" || r.Header.Get("Upgrade") != "" || len(headers) != 1 || len(r.Header.Values(deviceIDHeader))+len(r.Header.Values(deviceSecretHeader))+len(r.Header.Values(aiAgentTokenHeader)) != 0 {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	token, ok := strings.CutPrefix(headers[0], "Bearer ")
	sum := sha256.Sum256([]byte(token))
	if !ok || s.config.CLIRunReadTokenHash == [32]byte{} || subtle.ConstantTimeCompare(s.config.CLIRunReadTokenHash[:], sum[:]) != 1 {
		writeUnauthorized(w)
		return
	}
	var q struct {
		Actor     string `json:"actor_id"`
		Workspace string `json:"workspace_id"`
		Task      string `json:"task_id"`
		Thread    string `json:"thread_id"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	if decodeJSON(r, &q) != nil || !cliInstallationID(q.Actor) || !cliInstallationID(q.Workspace) || !cliInstallationID(q.Task) || !cliInstallationID(q.Thread) {
		writeError(w, http.StatusBadRequest, "invalid run")
		return
	}
	store, ok := s.assignment.(runStore)
	if !ok || s.aiAgent == nil {
		writeError(w, http.StatusServiceUnavailable, "run store unavailable")
		return
	}
	p := AuthorizationResult{PrincipalID: q.Actor, WorkspaceID: q.Workspace}
	h, err := s.aiAgent.ListAIAgentTaskThreadHistory(r.Context(), p, q.Task)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "thread unavailable")
		return
	}
	t, err := selectedRunThread(h, q.Task, q.Thread)
	if err != nil {
		writeError(w, http.StatusNotFound, "run not retained")
		return
	}
	view, err := store.externalRun(r.Context(), p, t, nil)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "run store unavailable")
		return
	}
	writeJSON(w, http.StatusOK, view)
}

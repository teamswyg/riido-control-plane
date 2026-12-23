package riidoaiserver

import (
	"net/http"
	"strings"
	"time"
)

func (s Server) presenceStore() *DynamoDBAIAgentClientSnapshot {
	store, ok := s.devices.(*PersistentAIAgentClientStore)
	if !ok || store == nil || s.daemonRuntime != store {
		return nil
	}
	native, _ := store.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	return native
}

func (s Server) handleDaemonPresence(w http.ResponseWriter, r *http.Request) {
	native := s.presenceStore()
	if native == nil {
		http.NotFound(w, r)
		return
	}
	id := strings.TrimSpace(r.Header.Get(deviceIDHeader))
	if id == "" || strings.TrimSpace(r.Header.Get(deviceSecretHeader)) == "" {
		writeUnauthorized(w)
		return
	}
	auth, ok := s.authorizeRequest(w, r, AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionProviderStatusWrite, DeviceID: id})
	if !ok {
		return
	}
	var req daemonPresenceRequest
	if err := decodeJSON(r, &req); err != nil || req.DaemonID == "" || req.PID <= 0 || req.StartedAt.IsZero() {
		writeError(w, http.StatusBadRequest, "invalid daemon presence")
		return
	}
	store := s.devices.(*PersistentAIAgentClientStore)
	store.mu.Lock()
	profile := store.expectedDaemonProfile
	store.mu.Unlock()
	if profile != "" && !daemonProfileMatches(profile, req.Profile) {
		writeError(w, http.StatusForbidden, "invalid profile")
		return
	}
	credential := sha256Hex([]byte(strings.TrimSpace(r.Header.Get(deviceSecretHeader))))
	refreshed, err := native.renewRuntimePresence(r.Context(), id, req.session(auth.PrincipalID, credential), req, time.Now().UTC())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "presence unavailable")
		return
	}
	if !refreshed {
		writeError(w, http.StatusConflict, "runtime registration required")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

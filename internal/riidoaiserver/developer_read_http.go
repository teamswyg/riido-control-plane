package riidoaiserver

import "net/http"

func (s Server) handleDeveloperReads(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	target, ok := developerReadTargetFromRequest(r)
	if !ok {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if s.config.DeveloperReads == nil {
		writeError(w, http.StatusServiceUnavailable, "developer reads are unavailable")
		return
	}
	principal, ok := s.config.DeveloperReads.verify(r, target)
	if !ok {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if s.aiAgent == nil {
		writeError(w, http.StatusServiceUnavailable, "developer reads are unavailable")
		return
	}
	if err := s.reconcileAIAgentTaskThreadProjections(r.Context(), principal, target.task); err != nil {
		writeError(w, http.StatusServiceUnavailable, "developer reads are unavailable")
		return
	}
	if target.kind == "agents" {
		s.writeDeveloperAgents(w, r, principal, target)
		return
	}
	s.writeDeveloperThreads(w, r, principal, target)
}

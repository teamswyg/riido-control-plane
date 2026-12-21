package riidoaiserver

import (
	"net/http"
)

func (s Server) handleAIAgentClientTaskAssignableAgents(w http.ResponseWriter, r *http.Request, taskID string) {
	principal, ok := s.authorizeAIAgentClient(w, r, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionRead, TaskID: taskID})
	if !ok {
		return
	}
	if err := s.reconcileAIAgentTaskThreadProjections(r.Context(), principal, ""); err != nil {
		writeThreadProjectionError(w, r, err)
		return
	}
	response, err := s.aiAgent.ListAIAgentTaskAssignableAgents(r.Context(), principal, taskID)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Agents = s.runtimeBoundAssignableAgents(response)
	if response.runtimeView != nil && r.URL.Query().Get("include_bootstrap") == "1" {
		viewer, ok := s.authorizeAIAgentClient(w, r, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionRead})
		if !ok {
			return
		}
		if viewer.PrincipalID != principal.PrincipalID || viewer.WorkspaceID != principal.WorkspaceID {
			writeError(w, http.StatusForbidden, "viewer mismatch")
			return
		}
		bootstrap, err := response.runtimeView.BootstrapAIAgentClient(r.Context(), viewer, ClientKindWeb)
		if err != nil {
			writeAIAgentClientError(w, err)
			return
		}
		response.Bootstrap = &bootstrap
	}
	writeJSON(w, http.StatusOK, response)
}

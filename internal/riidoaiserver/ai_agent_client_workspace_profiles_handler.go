package riidoaiserver

import (
	"errors"
	"net/http"
	"time"
)

func (s Server) handleAIAgentClientWorkspaceAssignedAgentProfiles(w http.ResponseWriter, r *http.Request) {
	if s.aiAgent == nil {
		writeError(w, http.StatusServiceUnavailable, "ai agent client store is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}
	principal, ok := s.authorizeAIAgentClient(w, r, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionRead})
	if !ok {
		return
	}
	if store, ok := s.aiAgent.(*PersistentAIAgentClientStore); ok {
		if native, ok := store.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && native != nil {
			s.readNativeWorkspaceProfiles(w, r, principal, store)
			return
		}
	}
	if err := s.reconcileAIAgentTaskThreadProjections(r.Context(), principal, ""); err != nil {
		writeThreadProjectionError(w, r, err)
		return
	}
	response, err := s.aiAgent.ListWorkspaceAssignedAgentProfiles(r.Context(), principal)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s Server) readNativeWorkspaceProfiles(w http.ResponseWriter, r *http.Request, principal AuthorizationResult, store *PersistentAIAgentClientStore) {
	var reader AssignmentProjectionReader
	var key string
	if assignment, supported := s.assignment.(AssignmentProjectionReader); supported {
		if reserved, ok := s.aiAgentGlobalReconcile.reserve(principal, time.Now()); ok {
			key, reader = reserved, assignment
		}
	}
	response, err := store.listWorkspaceProfilesWithReconcile(r.Context(), principal, reader)
	if err != nil {
		if key != "" {
			s.aiAgentGlobalReconcile.forget(key)
		}
		var repair workspaceProfileReconcileError
		if errors.As(err, &repair) {
			writeThreadProjectionError(w, r, repair.error)
		} else {
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, response)
}

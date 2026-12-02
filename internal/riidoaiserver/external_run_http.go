package riidoaiserver

import (
	"errors"
	"net/http"
)

func (s Server) writeRunChange(w http.ResponseWriter, r *http.Request, p AuthorizationResult, h AIAgentTaskThreadHistoryCollectionResponse, input runRequest) {
	store, ok := s.assignment.(runStore)
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "run store unavailable")
		return
	}
	t, err := selectedRunThread(h, input.TaskID, input.ThreadID)
	if err != nil || t.RunID != input.Input.RunID {
		writeError(w, http.StatusNotFound, "run not retained")
		return
	}
	view, err := store.externalRun(r.Context(), p, t, &input)
	switch {
	case err == nil:
		writeJSON(w, http.StatusOK, view)
	case errors.Is(err, errRunVersion):
		writeJSON(w, http.StatusConflict, struct {
			Error   string  `json:"error"`
			Current runView `json:"current"`
		}{"BRIEF_VERSION_CONFLICT", view})
	case errors.Is(err, ErrAuthorizationForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, errExternalSessionLost):
		writeError(w, http.StatusConflict, "LEASE_LOST")
	case errors.Is(err, errExternalSessionRequestConflict):
		writeError(w, http.StatusConflict, "RUN_CONFLICT")
	default:
		writeError(w, http.StatusServiceUnavailable, "run store unavailable")
	}
}

package riidoaiserver

import (
	"errors"
	"net/http"
)

func sessionWriteResponse(w http.ResponseWriter, result any, err error) {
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

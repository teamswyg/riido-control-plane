package riidoaiserver

import (
	"context"
	"errors"
	"net/http"
)

// An internal dependency cancellation with a live request is still a service failure.
func writeAuthorizationFailure(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrAuthorizationForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, ErrAuthorizationUnauthenticated):
		writeUnauthorized(w)
	case errors.Is(err, ErrAuthorizationInvalidCredential):
		writeUnauthorized(w)
	case errors.Is(err, context.Canceled) && r.Context().Err() == context.Canceled:
		writeError(w, http.StatusRequestTimeout, "authorization request cancelled")
	default:
		writeError(w, http.StatusServiceUnavailable, "authorization dependency unavailable")
	}
}

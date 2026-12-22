package riidoaiserver

import (
	"context"
	"errors"
	"net/http"
	"strconv"
)

func runReadPage(raw string) (int, error) {
	if raw == "" {
		return 1, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, errors.New("invalid page")
	}
	return n, nil
}

func writeRunReadFailure(w http.ResponseWriter, r *http.Request, stage string, err error) {
	logRequestFailure(r, stage, err)
	if errors.Is(err, context.Canceled) && r.Context().Err() == context.Canceled {
		writeError(w, http.StatusRequestTimeout, "run reads request cancelled")
		return
	}
	writeError(w, http.StatusServiceUnavailable, "run reads unavailable")
}

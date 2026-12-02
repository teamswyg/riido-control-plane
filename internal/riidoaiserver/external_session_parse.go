package riidoaiserver

import (
	"net/http"
)

func parseExternalSession(w http.ResponseWriter, r *http.Request, push, run bool) (SessionWriteTarget, externalSessionPush, runRequest, bool) {
	var target SessionWriteTarget
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	var input externalSessionPush
	var runInput runRequest
	var inputErr error
	switch {
	case run:
		inputErr = decodeJSON(r, &runInput)
		target = runInput.SessionWriteTarget
		if !runInput.valid() {
			inputErr = ErrAuthorizationForbidden
		}
	case push:
		inputErr = decodeJSON(r, &input)
		target = input.SessionWriteTarget
		if !input.valid() {
			inputErr = ErrAuthorizationForbidden
		}
	default:
		inputErr = decodeJSON(r, &target)
		if !target.request().valid() || target.ContentDigest != "" {
			inputErr = ErrAuthorizationForbidden
		}
	}
	if inputErr != nil || !cliInstallationID(target.WorkspaceID) || !cliInstallationID(target.TaskID) || !cliInstallationID(target.ThreadID) {
		writeError(w, 400, "invalid session request")
		return SessionWriteTarget{}, externalSessionPush{}, runRequest{}, false
	}
	return target, input, runInput, true
}

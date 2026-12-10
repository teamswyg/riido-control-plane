package riidoaiserver

import (
	"encoding/base64"
	"net/http"
	"strings"
)

func (s Server) handleExternalSession(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	agent := r.URL.Path == cliAgentExecutionPath
	push := r.URL.Path == externalPushPath
	run := r.URL.Path == externalRunPath
	if r.Method != http.MethodPost || r.RequestURI != r.URL.Path || (!agent && !run && !push && r.URL.Path != externalSessionPath) || r.URL.RawPath != "" || r.Header.Get("Origin") != "" || r.Header.Get("Upgrade") != "" || len(r.Header.Values(deviceIDHeader))+len(r.Header.Values(deviceSecretHeader))+len(r.Header.Values(aiAgentTokenHeader)) != 0 {
		writeError(w, 403, "forbidden")
		return
	}
	h := r.Header.Values("Authorization")
	if len(h) != 1 || !strings.HasPrefix(h[0], "Bearer "+externalSessionTicketPrefix) {
		writeUnauthorized(w)
		return
	}
	token := strings.TrimPrefix(h[0], "Bearer ")
	part := strings.TrimPrefix(token, externalSessionTicketPrefix)
	random, err := base64.RawURLEncoding.DecodeString(part)
	if err != nil || len(random) != 32 || base64.RawURLEncoding.EncodeToString(random) != part {
		writeUnauthorized(w)
		return
	}
	if agent {
		s.handleCLIAgentExecution(w, r, token)
		return
	}
	target, input, runInput, valid := parseExternalSession(w, r, push, run)
	if !valid {
		return
	}
	live, history, thread, ok := s.currentSessionThread(w, r, token, target)
	if !ok {
		return
	}
	var result any
	if run {
		s.writeRunChange(w, r, live, history, runInput)
		return
	}
	if push {
		queue, exists := s.assignment.(externalPushStore)
		if !exists {
			writeError(w, 503, "session queue unavailable")
			return
		}
		result, err = queue.queueExternalSummary(r.Context(), live, thread, input)
	} else {
		result, err = s.assignment.(externalSessionWriter).changeExternalSession(r.Context(), live, thread, target.request())
	}
	sessionWriteResponse(w, result, err)
}

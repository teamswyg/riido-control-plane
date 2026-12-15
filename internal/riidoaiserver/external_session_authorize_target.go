package riidoaiserver

import (
	"errors"
	"net/http"
)

func (s Server) authorizeSessionTarget(w http.ResponseWriter, r *http.Request, token string, target SessionWriteTarget) (AuthorizationResult, bool) {
	actor, err := s.config.SessionWriteAuthorizer.AuthorizeSessionWrite(r.Context(), token, target)
	if err != nil || !cliInstallationID(actor) {
		if errors.Is(err, ErrAuthorizationForbidden) || err == nil {
			if r.URL.Path == cliAgentExecutionPath {
				s.reportCLIExecutionDenial("initial_authorization")
			}
			writeError(w, 403, "forbidden")
		} else {
			writeError(w, 503, "session authorization unavailable")
		}
		return AuthorizationResult{}, false
	}
	return AuthorizationResult{PrincipalID: actor, WorkspaceID: target.WorkspaceID}, true
}

func (s Server) currentSessionThread(w http.ResponseWriter, r *http.Request, token string, target SessionWriteTarget) (AuthorizationResult, AIAgentTaskThreadHistoryCollectionResponse, AIAgentTaskThreadRecord, bool) {
	_, ok := s.assignment.(externalSessionWriter)
	if !ok || s.aiAgent == nil || s.config.SessionWriteAuthorizer == nil {
		writeError(w, 503, "session service unavailable")
		return AuthorizationResult{}, AIAgentTaskThreadHistoryCollectionResponse{}, AIAgentTaskThreadRecord{}, false
	}

	p, ok := s.authorizeSessionTarget(w, r, token, target)
	if !ok {
		return AuthorizationResult{}, AIAgentTaskThreadHistoryCollectionResponse{}, AIAgentTaskThreadRecord{}, false
	}
	history, err := s.aiAgent.ListAIAgentTaskThreadHistory(r.Context(), p, target.TaskID)
	if err != nil {
		writeError(w, 503, "thread history unavailable")
		return AuthorizationResult{}, AIAgentTaskThreadHistoryCollectionResponse{}, AIAgentTaskThreadRecord{}, false
	}
	thread, err := selectAIAgentHistoryThreadForFollowup(history, target.TaskID, target.ThreadID)
	if err != nil {
		writeError(w, 404, "thread not found")
		return AuthorizationResult{}, AIAgentTaskThreadHistoryCollectionResponse{}, AIAgentTaskThreadRecord{}, false
	}
	// Do not assume that reading thread history completed within the ticket's TTL.
	live, ok := s.authorizeSessionTarget(w, r, token, target)
	if !ok {
		return AuthorizationResult{}, AIAgentTaskThreadHistoryCollectionResponse{}, AIAgentTaskThreadRecord{}, false
	}
	if live.PrincipalID != p.PrincipalID {
		writeError(w, 403, "forbidden")
		return AuthorizationResult{}, AIAgentTaskThreadHistoryCollectionResponse{}, AIAgentTaskThreadRecord{}, false
	}
	return live, history, thread, true
}

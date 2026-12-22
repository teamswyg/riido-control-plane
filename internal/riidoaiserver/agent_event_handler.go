package riidoaiserver

import (
	"net/http"
	"time"
)

func (s Server) handleAgentEvent(w http.ResponseWriter, r *http.Request, agentID string) {
	if s.assignment == nil {
		writeError(w, http.StatusServiceUnavailable, "assignment store is not configured")
		return
	}
	auth, ok := s.authorizeRequest(w, r, AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionEventsWrite, AgentID: agentID})
	if !ok {
		return
	}
	var req AgentEventRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, ok := authenticatedCoverageEventContext(w, r, req, auth)
	if !ok {
		return
	}
	receivedAt := time.Now()
	response, err := s.assignment.RecordAgentEvent(ctx, agentID, req)
	if err != nil {
		status, message := agentEventErrorResponse(err)
		logAgentEventRejected(agentID, req, err, status)
		writeError(w, status, message)
		return
	}
	committedAt := time.Now()
	if recorder, ok := s.aiAgent.(AIAgentAssignmentEventRecorder); ok {
		if err := recorder.RecordAIAgentAssignmentEvent(r.Context(), agentID, req, response.Event); err != nil {
			logRequestFailure(r, "assignment_event_projection", err)
			writeError(w, http.StatusServiceUnavailable, "assignment event committed but client projection is pending; retry the same event")
			return
		}
	}
	if err := s.dispatchCommentMentions(r.Context(), response.Event); err != nil {
		writeError(w, http.StatusServiceUnavailable, "assignment event committed but comment handoff is pending; retry the same event")
		return
	}
	if err := s.publishAgentComment(r.Context(), response.Event); err != nil {
		writeError(w, http.StatusServiceUnavailable, "assignment event committed but comment publication is pending; retry the same event")
		return
	}
	s.scheduleCommentStatusReactions(r.Context(), AuthorizationResult{PrincipalID: response.Event.CreatedBy, WorkspaceID: response.Event.WorkspaceID}, response.Event.TaskID)
	s.scheduleAgentTaskStart(r.Context(), response.Event)
	logAgentResponseDelivery(req, response, receivedAt, committedAt, time.Now())
	s.scheduleAgentCommentCount(r.Context(), response.Event.WorkspaceID, response.Event.TaskID)
	writeJSON(w, http.StatusOK, response)
}

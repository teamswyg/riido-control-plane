package riidoaiserver

import (
	"context"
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
	internal := s.internalCommentStart(req, response)
	if internal || isAgentRunStartEvent(response.Event) && response.Assignment != nil && isCommentRun(*response.Assignment) {
		logCommentStart(response, receivedAt, committedAt)
	}
	if internal {
		writeJSON(w, http.StatusOK, response)
		return
	}
	// The journal has acknowledged this event. Finish its projection and
	// handoff synchronously even if the sender disconnects. Keep a hard limit
	// and return the existing same-event retry response on any failure.
	delivery, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 35*time.Second)
	defer cancel()
	if recorder, ok := s.aiAgent.(AIAgentAssignmentEventRecorder); ok {
		if err := s.ensureEventCommentPublication(delivery, response.Event); err != nil {
			logRequestFailure(r, "assignment_comment_publication", err)
			writeError(w, http.StatusServiceUnavailable, "assignment event committed but comment projection is pending; retry the same event")
			return
		}
		if err := recorder.RecordAIAgentAssignmentEvent(delivery, agentID, req, response.Event); err != nil {
			logRequestFailure(r, "assignment_event_projection", err)
			writeError(w, http.StatusServiceUnavailable, "assignment event committed but client projection is pending; retry the same event")
			return
		}
	}
	if err := s.dispatchCommentMentions(delivery, response.Event); err != nil {
		writeError(w, http.StatusServiceUnavailable, "assignment event committed but comment handoff is pending; retry the same event")
		return
	}
	if err := s.publishAgentComment(delivery, response.Event); err != nil {
		writeError(w, http.StatusServiceUnavailable, "assignment event committed but comment publication is pending; retry the same event")
		return
	}
	s.scheduleCommentStatusReactions(delivery, AuthorizationResult{PrincipalID: response.Event.CreatedBy, WorkspaceID: response.Event.WorkspaceID}, response.Event.TaskID)
	s.scheduleAgentTaskStart(delivery, response.Event)
	logAgentResponseDelivery(req, response, receivedAt, committedAt, time.Now())
	s.scheduleAgentCommentCount(delivery, response.Event.WorkspaceID, response.Event.TaskID)
	writeJSON(w, http.StatusOK, response)
}

package riidoaiserver

import (
	"context"
	"net/http"
	"time"
)

func (s Server) handleAIAgentClientTasksV3(w http.ResponseWriter, r *http.Request) {
	if s.aiAgent == nil {
		writeError(w, http.StatusServiceUnavailable, "ai agent client store is not configured")
		return
	}
	taskID, suffix, ok := splitNestedResourcePath(r.URL.Path, "/v3/client/ai-agent/tasks/")
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	switch {
	case suffix == "threads" && r.Method == http.MethodGet:
		s.handleAIAgentClientTaskThreadsV3(w, r, taskID)
	default:
		writeMethodNotAllowed(w)
	}
}

func (s Server) handleAIAgentClientTaskThreadsV3(w http.ResponseWriter, r *http.Request, taskID string) {
	timing := threadHistoryTiming{started: time.Now(), stage: "authorization"}
	defer timing.observe(r.Context(), sseLogRoute(r))
	ctx := context.WithValue(r.Context(), threadHistoryTimingContextKey{}, &timing)
	principal, ok := s.authorizeAIAgentClient(w, r, AuthorizationRequest{
		Resource: AuthorizationResourceAIAgentClient,
		Action:   AuthorizationActionRead,
		TaskID:   taskID,
	})
	if !ok {
		return
	}
	timing.advance("projection_reconcile")
	var inactive threadHistoryInactiveRead
	if err := s.reconcileAIAgentThreadHistory(ctx, principal, taskID, &inactive); err != nil {
		writeThreadProjectionError(w, r, err)
		return
	}
	response, err := inactive.response, inactive.err
	if !inactive.ready {
		timing.advance("thread_history")
		response, err = s.aiAgent.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
	}
	if err != nil {
		logRequestFailure(r, "thread_history", err)
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	timing.advance("reaction_schedule")
	s.scheduleCommentStatusReactions(r.Context(), principal, taskID)
	timing.advance("response")
	s.repairAgentCommentCount(r.Context(), principal.WorkspaceID, taskID)
	writeJSON(w, http.StatusOK, response)
	timing.success = true
}

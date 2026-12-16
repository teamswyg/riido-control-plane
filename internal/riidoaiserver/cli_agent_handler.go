package riidoaiserver

import (
	"context"
	"errors"
	"net/http"
)

func (s Server) handleCLIAgentExecution(w http.ResponseWriter, r *http.Request, token string) {
	var in cliAgentExecution
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	if decodeJSON(r, &in) != nil || !in.valid() {
		writeError(w, http.StatusBadRequest, "invalid execution request")
		return
	}
	if s.config.SessionWriteAuthorizer == nil || s.aiAgent == nil || s.assignment == nil || s.config.CommentDelivery.EvidenceBaseURL == "" || s.config.CommentDelivery.Key == "" {
		writeError(w, http.StatusServiceUnavailable, "execution unavailable")
		return
	}
	target := in.target()
	actor, ok := s.authorizeSessionTarget(w, r, token, target)
	if !ok {
		return
	}
	ctx := r.Context()
	release, err := s.taskAgentExecutionGate.beginPublication(ctx, in.TaskID)
	if err != nil {
		writeError(w, 409, "execution busy")
		return
	}
	defer release()
	recheck := func() error {
		current, err := s.config.SessionWriteAuthorizer.AuthorizeSessionWrite(ctx, token, target)
		if err != nil {
			return s.cliExecutionError("reauthorization", err)
		}
		if current != actor.PrincipalID {
			return s.cliExecutionError("actor_changed", ErrAuthorizationForbidden)
		}
		return nil
	}
	result, err := s.applyCLIExecution(ctx, actor, in, recheck)
	switch {
	case errors.Is(err, ErrAuthorizationForbidden), errors.Is(err, ErrAIAgentNotFound):
		writeError(w, 403, "forbidden")
	case errors.Is(err, ErrAIAgentTaskThreadConflict), errors.Is(err, errThreadMessageExecutionCancelled), isNativeSessionConflict(err):
		writeError(w, 409, "execution changed")
	case err != nil:
		writeError(w, 503, "execution unavailable")
	case result.TaskID != in.TaskID || result.AgentID != in.AgentID:
		writeError(w, 503, "execution result unavailable")
	default:
		writeJSON(w, http.StatusAccepted, cliAgentResult{TaskID: result.TaskID, AgentID: result.AgentID, ThreadID: result.ThreadID, AssignmentID: result.AssignmentID, RunID: result.RunID, State: string(result.AssignmentState), Status: string(result.WorkStatus)})
	}
}

// Retry a lost reply against its original parent only to read the actor's
// receipt. A new request on that parent must never create another assignment.
func (s Server) priorCLIExecution(ctx context.Context, actor AuthorizationResult, in cliAgentExecution, history AIAgentTaskThreadHistoryCollectionResponse, req AssignAIAgentTaskRequest) (AIAgentTaskActionResponse, bool, error) {
	targetErr := in.checkThread(actor.PrincipalID, history)
	if in.Action == "agent-send" && errors.Is(targetErr, errCLIThreadContinued) {
		req.RequestID = threadMessageRequestID(in.ThreadID, req.RequestID)
	} else if in.Action != "agent-start" {
		return AIAgentTaskActionResponse{}, false, targetErr
	}
	response, found, err := s.findTaskRequestReceipt(ctx, actor, in.TaskID, req)
	if err != nil || found {
		return response, found, err
	}
	return AIAgentTaskActionResponse{}, false, targetErr
}

// Only static stage names cross the reporting boundary. The original error
// stays local so the response and the authorization decision remain unchanged.
func (s Server) reportCLIExecutionDenial(stage string) {
	if s.config.CLIAgentDenied != nil {
		s.config.CLIAgentDenied(stage)
	}
}

func (s Server) cliExecutionError(stage string, err error) error {
	if errors.Is(err, ErrAuthorizationForbidden) || errors.Is(err, ErrAIAgentNotFound) {
		s.reportCLIExecutionDenial(stage)
	}
	return err
}

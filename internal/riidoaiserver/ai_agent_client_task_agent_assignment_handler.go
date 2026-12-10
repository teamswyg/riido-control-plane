package riidoaiserver

import (
	"context"
	"net/http"
)

func (s Server) handleAIAgentClientCreateTaskAgentAssignment(w http.ResponseWriter, r *http.Request, taskID string) {
	if aiAgentWorkspaceIDFromRequest(r) == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if s.assignment == nil {
		writeError(w, http.StatusServiceUnavailable, "assignment store is not configured")
		return
	}
	principal, ok := s.authorizeAIAgentClient(w, r, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionAssign, TaskID: taskID})
	if !ok {
		return
	}
	bearerToken, _ := requestToken(r)
	var req AssignAIAgentTaskRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	release, err := s.taskAgentExecutionGate.beginPublication(r.Context(), taskID)
	if err != nil {
		writeAIAgentClientError(w, err)
		return
	}
	defer release()
	if err := s.reconcileAIAgentTaskThreadProjections(r.Context(), principal, taskID); err != nil {
		writeThreadProjectionError(w, r, err)
		return
	}
	response, found, lookupErr := s.findTaskRequestReceipt(r.Context(), principal, taskID, req)
	if lookupErr != nil {
		writeAIAgentClientError(w, lookupErr)
		return
	}
	if found {
		writeJSON(w, http.StatusAccepted, response)
		return
	}
	composedReq, err := s.assignRequestFromAIAgentClientTaskResult(r.Context(), principal, bearerToken, taskID, req)
	if err != nil {
		writeAIAgentClientError(w, err)
		return
	}
	response, err = s.publishTaskAssignment(r.Context(), principal, taskID, req, composedReq)
	if err != nil {
		writeAIAgentClientError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, response)
}

func (s Server) publishTaskAssignment(ctx context.Context, principal AuthorizationResult, taskID string, req AssignAIAgentTaskRequest, composedReq composedAssignRequest) (AIAgentTaskActionResponse, error) {
	if composedReq.IntentGateRequired {
		req.intentGateRequired = true
		return s.aiAgent.CreateAIAgentTaskAgentAssignment(ctx, principal, taskID, req)
	}
	if err := s.prepareDirectAssignment(ctx, principal, taskID, &req, &composedReq); err != nil {
		return AIAgentTaskActionResponse{}, err
	}
	assignmentReq := composedReq.Request
	creationContext, creationReceipt := withTaskAgentCreationReceipt(ctx)
	assignment, err := s.assignment.AssignTaskAdditive(creationContext, taskID, assignmentReq)
	if err != nil {
		return AIAgentTaskActionResponse{}, err
	}
	req.AssignmentID, req.durableState = assignment.ID, assignmentClientResponseDurableState(assignment)
	if owner, ok := s.assignment.(interface{ taskAgentGenerationSupported() bool }); ok && owner.taskAgentGenerationSupported() && assignmentSequence(assignment.ID) == 0 {
		req.membershipPublicationGeneration = taskAgentAssignmentGeneration(assignment)
	}
	response, err := s.aiAgent.CreateAIAgentTaskAgentAssignment(ctx, principal, taskID, req)
	if err != nil {
		s.recoverTaskAgentPublication(ctx, assignment, creationReceipt)
		return AIAgentTaskActionResponse{}, err
	}
	s.captureAssignmentContext(ctx, assignment, composedReq.TaskContext, (assignmentContextTrigger{Kind: AssignmentContextTriggerAssign, ID: req.RequestID, RequesterAdmin: aiAgentIsAdmin(principal)}).withThread(assignment, response, nil))
	return response, nil
}

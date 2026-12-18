package riidoaiserver

import (
	"context"
	"errors"
)

func (s Server) createThreadMessageToolApprovalDecision(
	ctx context.Context,
	principal AuthorizationResult,
	taskID string,
	threadID string,
	req CreateAIAgentTaskThreadMessageRequest,
) (AIAgentTaskActionResponse, bool, error) {
	decisionKind, expectedStatus := ApprovalDecisionApprove, ApprovalApproved
	reason := "approved from AI agent thread message"
	if threadMessageDeniesToolApproval(req.Body) {
		decisionKind, expectedStatus = ApprovalDecisionDeny, ApprovalDenied
		reason = "denied from AI agent thread message"
	} else if !threadMessageApprovesToolApproval(req.Body) {
		return AIAgentTaskActionResponse{}, false, nil
	}
	store, ok := s.assignment.(AssignmentToolApprovalStore)
	if !ok {
		return AIAgentTaskActionResponse{}, false, nil
	}
	threads, err := s.aiAgent.ListAIAgentTaskThreads(ctx, principal, taskID)
	if err != nil {
		return AIAgentTaskActionResponse{}, true, err
	}
	thread, err := selectAIAgentThreadForFollowup(threads, threadID)
	if err != nil {
		return AIAgentTaskActionResponse{}, true, err
	}
	mentions, err := commentMentionIDs(req.Body)
	if err != nil {
		return AIAgentTaskActionResponse{}, true, err
	}
	if len(mentions) > 0 && (len(mentions) != 1 || mentions[0] != thread.AgentID) {
		return AIAgentTaskActionResponse{}, false, nil
	}
	approval, ok, err := pendingThreadToolApproval(ctx, store, taskID, thread)
	if err != nil {
		return AIAgentTaskActionResponse{}, true, err
	}
	if !ok {
		if decisionKind == ApprovalDecisionDeny || threadMessageTargetsOnlyToolApproval(req.Body) {
			// Reject the decision, without rewriting the execution it refers to.
			return AIAgentTaskActionResponse{}, true, errors.New(clientMessageToolApprovalUnavailable) //nolint:staticcheck // Preserve the localized API sentence and its punctuation.
		}
		// Without a current tool request, consent is an ordinary followup.
		return AIAgentTaskActionResponse{}, false, nil
	}
	if replay, found, err := s.findTaskRequestReceipt(ctx, principal, taskID, AssignAIAgentTaskRequest{AgentID: thread.AgentID, RequestID: threadMessageRequestID(threadID, req.RequestID)}); err != nil || found {
		return replay, true, err
	}
	decision := ToolApprovalDecision{
		ApprovalID:   approval.ApprovalID,
		AssignmentID: approval.AssignmentID,
		Decision:     decisionKind,
		DecidedBy:    principal.PrincipalID,
		Reason:       reason,
	}
	result, saved, err := store.DecideToolApproval(ctx, taskID, decision)
	if err != nil {
		return AIAgentTaskActionResponse{}, true, err
	}
	if result.Status != expectedStatus || saved == nil {
		return AIAgentTaskActionResponse{}, true, errors.New("tool approval decision was not applied")
	}
	req.AssignmentID = approval.AssignmentID
	req.toolApproval = true
	response, err := s.aiAgent.CreateAIAgentTaskThreadMessage(ctx, principal, taskID, thread.ThreadID, req)
	return response, true, err
}

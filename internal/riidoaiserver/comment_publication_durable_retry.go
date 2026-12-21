package riidoaiserver

import "context"

// A durable run may already be executing when comment projection times out.
// Rebuilding its prompt/history on every delivery retry can keep timing out
// before the source comment is restored. Publish the same run instead.
func (s Server) restoreDurableCommentPublication(ctx context.Context, principal AuthorizationResult, evidence verifiedCommentDelivery, request AssignAIAgentTaskRequest) (AIAgentTaskActionResponse, bool, error) {
	if request.commentInvocation == nil || request.commentInvocation.OriginAssignmentID != "" {
		return AIAgentTaskActionResponse{}, false, nil
	}
	reader, ok := s.assignment.(AssignmentProjectionReader)
	if !ok {
		return AIAgentTaskActionResponse{}, false, nil
	}
	projection, found, err := reader.LoadAssignmentProjection(ctx, taskRequestReceiptKey(principal, evidence.TaskID, request))
	if err != nil || !found {
		return AIAgentTaskActionResponse{}, found, err
	}
	assignment := projection.Assignment
	if assignment.TaskID != evidence.TaskID || assignment.AgentID != request.AgentID ||
		assignment.WorkspaceID != principal.WorkspaceID || assignment.CreatedBy != principal.PrincipalID ||
		assignment.RequestID != request.RequestID {
		return AIAgentTaskActionResponse{}, true, ErrAIAgentTaskThreadConflict
	}
	if !sameRecoveryPolicy(assignment.RecoveryPolicy, request.RecoveryPolicy) {
		return AIAgentTaskActionResponse{}, true, errRecoveryPolicyChanged
	}
	request.AssignmentID = assignment.ID
	request.durableState = assignmentClientResponseDurableState(assignment)
	bindCommentConversationSource(evidence, &request)
	if owner, ok := s.assignment.(interface{ taskAgentGenerationSupported() bool }); ok && owner.taskAgentGenerationSupported() && assignmentSequence(assignment.ID) == 0 {
		request.membershipPublicationGeneration = taskAgentAssignmentGeneration(assignment)
	}
	response, err := s.aiAgent.CreateAIAgentTaskAgentAssignment(ctx, principal, evidence.TaskID, request)
	if err == nil {
		s.captureAssignmentContext(ctx, assignment, &evidence.Context, assignmentContextTrigger{Kind: AssignmentContextTriggerComment, ID: evidence.CommentID, RequesterAdmin: aiAgentIsAdmin(principal)})
	}
	return response, true, err
}

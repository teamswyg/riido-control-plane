package riidoaiserver

import "context"

func (s Server) applyCLIExecution(ctx context.Context, actor AuthorizationResult, in cliAgentExecution, recheck func() error) (AIAgentTaskActionResponse, error) {
	var empty AIAgentTaskActionResponse
	evidence, err := s.readAgentExecutionEvidence(ctx, actor, in.TeamID, in.TaskID)
	if err != nil {
		return empty, err
	}
	if err = s.reconcileAIAgentTaskThreadProjections(ctx, actor, in.TaskID); err != nil {
		return empty, err
	}
	history, err := s.aiAgent.ListAIAgentTaskThreadHistory(ctx, actor, in.TaskID)
	if err != nil {
		return empty, err
	}
	// Namespace receipts so a CLI retry cannot collide with a web request.
	requestID := "personal-cli:" + in.Action + ":" + in.Key
	req := AssignAIAgentTaskRequest{AgentID: in.AgentID, RequestID: requestID, Instruction: in.Message, VerifiedTaskContext: &evidence.Context}
	if in.Action == "agent-start" {
		if response, found, err := s.findTaskRequestReceipt(ctx, actor, in.TaskID, req); err != nil || found {
			return response, err
		}
	}
	if err = in.checkThread(actor.PrincipalID, history); err != nil {
		return empty, err
	}
	switch in.Action {
	case "agent-start":
		composed, err := s.assignRequestFromAIAgentClientTaskResult(ctx, actor, "", in.TaskID, req)
		if err != nil {
			return empty, err
		}
		if err = recheck(); err != nil {
			return empty, err
		}
		return s.publishTaskAssignment(ctx, actor, in.TaskID, req, composed)
	case "agent-stop":
		if err = recheck(); err != nil {
			return empty, err
		}
		return s.stopAIAgentTaskAgentAssignment(ctx, actor, in.TaskID, in.AgentID, AgentAssignmentActionRequest{AssignmentID: in.AssignmentID})
	case "agent-send":
		// This route can only address one agent. Tool decisions require their own UI.
		ids, err := commentMentionIDs(in.Message)
		if err != nil || len(ids) > 0 || threadMessageApprovesToolApproval(in.Message) || threadMessageDeniesToolApproval(in.Message) {
			return empty, ErrAuthorizationForbidden
		}
		msg := CreateAIAgentTaskThreadMessageRequest{RequestID: requestID, Body: in.Message, verifiedTaskContext: &evidence.Context}
		ready, err := s.prepareThreadMessage(ctx, actor, "", in.TaskID, in.ThreadID, msg)
		if err != nil {
			return empty, err
		}
		if ready.Replay != nil {
			return *ready.Replay, nil
		}
		if ready.Selected.AssignmentID != in.AssignmentID || ready.Selected.AgentID != in.AgentID || ready.Selected.RunID != in.RunID || ready.Selected.RequestedBy != actor.PrincipalID {
			return empty, ErrAIAgentTaskThreadConflict
		}
		if ready.StartsNewExecution && ready.Selected.WorkStatus != AgentWorkStatusWaitingForUser {
			return empty, ErrAIAgentTaskThreadConflict
		}
		if err = recheck(); err != nil {
			return empty, err
		}
		return s.publishThreadReply(ctx, actor, in.TaskID, in.ThreadID, preparedThreadReply{Message: msg, Prepared: ready})
	default:
		return empty, ErrAuthorizationForbidden
	}
}

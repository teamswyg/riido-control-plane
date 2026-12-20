package riidoaiserver

import "context"

func (s Server) applyCLIExecution(ctx context.Context, actor AuthorizationResult, in cliAgentExecution, recheck func() error) (AIAgentTaskActionResponse, error) {
	var empty AIAgentTaskActionResponse
	evidence, err := s.readAgentExecutionEvidence(ctx, actor, in.TeamID, in.TaskID)
	if err != nil {
		return empty, s.cliExecutionError("task_evidence", err)
	}
	if err = s.reconcileAIAgentTaskThreadProjections(ctx, actor, in.TaskID); err != nil {
		return empty, s.cliExecutionError("reconcile", err)
	}
	history, err := s.aiAgent.ListAIAgentTaskThreadHistory(ctx, actor, in.TaskID)
	if err != nil {
		return empty, s.cliExecutionError("history", err)
	}
	// Namespace receipts so a CLI retry cannot collide with a web request.
	requestID := in.requestID()
	req := AssignAIAgentTaskRequest{AgentID: in.AgentID, RequestID: requestID, Instruction: in.Message, cliExecution: &in, VerifiedTaskContext: &evidence.Context}
	previous, found, err := s.priorCLIExecution(ctx, actor, in, history, req)
	if err != nil {
		return empty, s.cliExecutionError("prior_request", err)
	}
	if found {
		return previous, recheck()
	}
	switch in.Action {
	case "agent-start":
		composed, err := s.assignRequestFromAIAgentClientTaskResult(ctx, actor, "", in.TaskID, req)
		if err != nil {
			return empty, s.cliExecutionError("prepare_start", err)
		}
		if err = recheck(); err != nil {
			return empty, err
		}
		out, err := s.publishTaskAssignment(ctx, actor, in.TaskID, req, composed)
		return out, s.cliExecutionError("publish_start", err)
	case "agent-stop":
		if err = recheck(); err != nil {
			return empty, err
		}
		out, err := s.stopAIAgentTaskAgentAssignment(ctx, actor, in.TaskID, in.AgentID, AgentAssignmentActionRequest{AssignmentID: in.AssignmentID, cliExecution: &in})
		return out, s.cliExecutionError("stop", err)
	case "agent-send":
		// This route can only address one agent. Tool decisions require their own UI.
		ids, err := commentMentionIDs(in.Message)
		if err != nil || len(ids) > 0 || threadMessageApprovesToolApproval(in.Message) || threadMessageDeniesToolApproval(in.Message) {
			return empty, s.cliExecutionError("message_policy", ErrAuthorizationForbidden)
		}
		msg := CreateAIAgentTaskThreadMessageRequest{RequestID: requestID, Body: in.Message, cliExecution: &in, verifiedTaskContext: &evidence.Context}
		ready, err := s.prepareThreadMessage(ctx, actor, "", in.TaskID, in.ThreadID, msg)
		if err != nil {
			return empty, s.cliExecutionError("prepare_reply", err)
		}
		if ready.Replay != nil {
			return *ready.Replay, recheck()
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
		out, err := s.publishThreadReply(ctx, actor, in.TaskID, in.ThreadID, preparedThreadReply{Message: msg, Prepared: ready})
		return out, s.cliExecutionError("publish_reply", err)
	default:
		return empty, ErrAuthorizationForbidden
	}
}

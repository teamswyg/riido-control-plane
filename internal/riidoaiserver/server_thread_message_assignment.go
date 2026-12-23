package riidoaiserver

import (
	"context"
	"errors"
	"strings"
)

func (s Server) readTaskThreadMessageContext(ctx context.Context, principal AuthorizationResult, taskID, threadID string, req CreateAIAgentTaskThreadMessageRequest) (AIAgentTaskThreadRecord, AIAgentTaskThreadHistoryCollectionResponse, error) {
	taskID, threadID = strings.TrimSpace(taskID), strings.TrimSpace(threadID)
	if taskID == "" || threadID == "" || strings.TrimSpace(req.Body) == "" {
		return AIAgentTaskThreadRecord{}, AIAgentTaskThreadHistoryCollectionResponse{}, errors.New("task_id, thread_id and body are required")
	}
	if err := s.reconcileAIAgentTaskThreadProjections(ctx, principal, taskID); err != nil {
		return AIAgentTaskThreadRecord{}, AIAgentTaskThreadHistoryCollectionResponse{}, err
	}
	history, err := s.aiAgent.ListAIAgentTaskThreadHistory(ctx, principal, taskID)
	if err != nil {
		return AIAgentTaskThreadRecord{}, history, err
	}
	selected, err := selectAIAgentHistoryThreadForFollowup(history, taskID, threadID)
	return selected, history, err
}

func (s Server) assignRequestFromAIAgentTaskThreadMessage(ctx context.Context, principal AuthorizationResult, bearerToken, taskID, threadID string, req CreateAIAgentTaskThreadMessageRequest, selectedThread AIAgentTaskThreadRecord, history AIAgentTaskThreadHistoryCollectionResponse) (composedAssignRequest, error) {
	target := threadMessageExecutionThread(selectedThread, history, req.targetAgentID)
	composed, err := s.assignRequestFromAIAgentClientTaskResult(ctx, principal, bearerToken, taskID, AssignAIAgentTaskRequest{
		AgentID:             target.AgentID,
		RequestID:           threadMessageRequestID(threadID, req.RequestID),
		DocumentSnapshot:    req.DocumentSnapshot,
		VerifiedTaskContext: req.verifiedTaskContext,
	})
	if err != nil {
		return composedAssignRequest{}, err
	}
	assignmentReq := &composed.Request
	since, err := s.applyThreadNativeResume(ctx, principal, target, assignmentReq, composed.AgentOwnerPrincipalID)
	if errors.Is(err, errNativeSessionUnavailable) {
		recovered, recoveryErr := s.preparePreStartRetry(ctx, principal, target, history, assignmentReq, composed.TaskContext, req.Body)
		if recoveryErr != nil {
			return composedAssignRequest{}, recoveryErr
		}
		if recovered {
			return composed, nil
		}
	}
	if err != nil {
		return composedAssignRequest{}, err
	}
	if assignmentReq.ResumeSessionID != "" {
		assignmentReq.Prompt = resumedFollowupPrompt(req.Body, target, req, history.Threads, since)
	} else {
		assignmentReq.Prompt = appendAIAgentTaskThreadMessagePrompt(assignmentReq.Prompt, selectedThread, req, history.Threads...)
	}
	return composed, nil
}

func selectAIAgentThreadForFollowup(threads AIAgentTaskThreadCollectionResponse, threadID string) (AIAgentTaskThreadRecord, error) {
	for _, thread := range threads.Threads {
		if thread.ThreadID == threadID {
			return thread, nil
		}
	}
	return AIAgentTaskThreadRecord{}, ErrAIAgentNotFound
}

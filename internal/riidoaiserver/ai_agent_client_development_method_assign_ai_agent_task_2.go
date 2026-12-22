package riidoaiserver

import (
	"context"
	"errors"
	"strings"
	"time"
)

func (s *DevelopmentAIAgentClientStore) assignAIAgentTask(ctx context.Context, principal AuthorizationResult, taskID string, req AssignAIAgentTaskRequest, stopExistingTaskThreads bool) (AIAgentTaskActionResponse, error) {
	if err := ctx.Err(); err != nil {
		return AIAgentTaskActionResponse{}, err
	}
	taskID = strings.TrimSpace(taskID)
	req.AgentID = strings.TrimSpace(req.AgentID)
	req.AssignmentID = strings.TrimSpace(req.AssignmentID)
	if taskID == "" {
		return AIAgentTaskActionResponse{}, errors.New("task_id is required")
	}
	if req.AgentID == "" {
		return AIAgentTaskActionResponse{}, errors.New("agent_id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	agent, ok := s.visibleAgent(principal, req.AgentID)
	if !ok {
		return AIAgentTaskActionResponse{}, ErrAIAgentNotFound
	}
	receiptKey := taskRequestReceiptKey(principal, taskID, req)
	if response, found, err := s.readTaskRequestReceiptLocked(receiptKey, principal, req.cliExecution); found || err != nil {
		s.releaseReplayedCommentThreadLinkLocked(req.AssignmentID, found && err == nil)
		return response, err
	}
	if receiptKey != "" && req.intentGateRequired && req.AssignmentID == "" {
		req.AssignmentID = intentGateAssignmentIDPrefix + receiptKey
	}
	// Replaying a request after explicit unassignment must not re-add membership.
	if req.AssignmentID != "" {
		for _, thread := range s.taskThreads[taskID] {
			if thread.AssignmentID == req.AssignmentID && thread.AgentID == req.AgentID {
				thread = s.restoreRuntimeThreadCommentPublicationLocked(principal, agent, thread, req)
				return s.rememberTaskRequestReceiptLocked(receiptKey, req.cliExecution, actionResponseFromThread(thread, principal.WorkspaceID)), nil
			}
		}
	}
	s.assignTaskAgentMemberLocked(taskID, agent)
	if thread, ok := s.activeTaskThreadForAgentLocked(taskID, agent.AgentID); ok && canReuseActiveTaskThreadForAssignment(thread, req.AssignmentID) {
		s.releasePendingCommentThreadLinkLocked(req.AssignmentID)
		return s.rememberTaskRequestReceiptLocked(receiptKey, req.cliExecution, actionResponseFromThread(thread, principal.WorkspaceID)), nil
	}
	if stopExistingTaskThreads {
		s.markTaskActiveThreadsStoppedLocked(taskID, AgentTaskCommentStoppedByUserRequest, clientMessageTaskStopped)
		if refreshed, ok := s.visibleAgent(principal, agent.AgentID); ok {
			agent = refreshed
		}
	}
	sequence := nextTaskThreadSequence(s.taskThreads[taskID])
	req.AssignmentID = taskAssignmentIDForRequest(taskID, sequence, req)
	response := AIAgentTaskActionResponse{
		SchemaVersion:   SchemaVersion,
		TaskID:          taskID,
		AssignmentID:    req.AssignmentID,
		AgentID:         agent.AgentID,
		AgentSnapshot:   s.agentSnapshotFromAgent(agent, time.Now().UTC()),
		RunID:           "run-dev-assignment-" + taskID + "-" + sequence,
		WorkStatus:      AgentWorkStatusRunning,
		AssignmentState: AgentAssignmentStateRunning,
		CommentKind:     AgentTaskCommentAssignmentStarted,
		Message:         clientMessageTaskRunning,
	}
	response.ThreadID = threadIDForRun(response.TaskID, response.AgentID, response.RunID)
	applyAssignmentStartProjection(&response, agent.WorkStatus, req)
	if assignmentStateIsKnown(req.durableState) {
		response.Message = ""
		applyAssignmentStateActionResponse(&response, req.durableState)
	}
	response = actionResponseWithActiveStream(response, principal.WorkspaceID)
	agent.WorkStatus = response.WorkStatus
	agent.Editability = AgentEditabilityBlockedAssignedTasks
	agent.AssignedTaskCount++
	s.agents[agent.AgentID] = agent
	if req.conversationID != "" {
		s.adoptPendingCommentThreadPlacementLocked(taskID, agent.AgentID, &req)
		s.adoptLegacyCommentConversationsLocked(taskID, req)
		sourceMessageID := req.SourceMessageID
		if sourceMessageID == "" {
			sourceMessageID = req.SourceCommentID
		}
		s.upsertTaskThreadMessageFromActionLocked(response, sourceMessageID, req.conversationID, req.parentThreadID)
	}
	if !req.skipSourceMessage {
		s.appendThreadUserMessageLocked(response, principal, req.Instruction, req.SourceCommentID, req.sourceMessageObservedAt)
	}
	s.upsertTaskThreadFromActionLocked(response, req.SourceCommentID)
	if req.directRootTeamID != "" {
		req.commentInvocation = newDirectInvocation(response, principal, req.directRootTeamID)
	}
	for i := range s.taskThreads[taskID] {
		if s.taskThreads[taskID][i].ThreadID == response.ThreadID {
			s.taskThreads[taskID][i].CommentInvocation = copyCommentInvocation(req.commentInvocation)
		}
	}
	s.recordTaskThreadRequesterLocked(response.TaskID, response.ThreadID, principal.PrincipalID)
	agent = s.projectAgentWorkStatusFromThreadsLocked(agent)
	s.agents[agent.AgentID] = agent
	s.assignTaskAgentMemberLocked(taskID, agent)

	s.appendAgentTaskActionEvent(response)
	s.appendTaskNotificationLocked(TaskEvent{EventID: "started:" + response.AssignmentID, AssignmentID: response.AssignmentID, TaskID: taskID, AgentID: response.AgentID, WorkspaceID: principal.WorkspaceID, CreatedBy: principal.PrincipalID, At: time.Now().UTC()}, response)
	s.releasePendingCommentThreadLinkLocked(req.AssignmentID)
	s.rememberTaskRequestReceiptLocked(receiptKey, req.cliExecution, response)
	return clientVisibleQueuedActionResponse(response), nil
}

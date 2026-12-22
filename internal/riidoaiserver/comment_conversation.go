package riidoaiserver

import (
	"context"
	"fmt"
	"strings"
	"time"
)

var errCommentConversationBusy = fmt.Errorf("%w: conversation execution is still active", ErrAIAgentTaskThreadConflict)

// The root is supplied only by the authenticated comment evidence service.
// A triggering reply is a message identity, never a new conversation identity.
func (s Server) prepareCommentConversation(ctx context.Context, principal AuthorizationResult, evidence verifiedCommentDelivery, publication *AssignAIAgentTaskRequest, req *AssignRequest, owner string) error {
	bindCommentConversationSource(evidence, publication)
	history, err := s.commentConversationHistory(ctx, principal, evidence, publication)
	if err != nil {
		return err
	}
	if reuseOwnCommentExecution(history.Threads, evidence.TaskID, publication, *req) {
		return nil
	}
	var previous *AIAgentTaskThreadHistoryRecord
	for i := range history.Threads {
		row := &history.Threads[i]
		if row.TaskID != evidence.TaskID || row.ConversationID != publication.conversationID {
			continue
		}
		if publication.parentThreadID == "" {
			publication.parentThreadID = row.ThreadID
		}
		if row.AgentID == evidence.AgentID && (previous == nil || row.StartedAt.After(previous.StartedAt)) {
			previous = row
		}
	}
	selected := AIAgentTaskThreadRecord{TaskID: evidence.TaskID, AgentID: evidence.AgentID, ConversationID: publication.conversationID}
	var since time.Time
	if previous != nil {
		selected, err = selectAIAgentHistoryThreadForFollowup(history, evidence.TaskID, previous.ThreadID)
		if err != nil {
			return err
		}
		if !taskThreadMessageStartsNewExecution(selected) || (selected.WorkStatus == AgentWorkStatusWaitingForUser && selected.AssignmentState == AgentAssignmentStateRunning) {
			return errCommentConversationBusy
		}
		var resumeErr error
		var restart bool
		since, restart, resumeErr = s.planThreadNativeResume(ctx, principal, selected, req, owner)
		if resumeErr != nil {
			return resumeErr
		}
		if !restart && nativeFollowupProvider(req.RuntimeProvider) && !isNonDurableAssignmentID(selected.AssignmentID) && req.ResumeSessionID == "" {
			return ErrAIAgentTaskThreadConflict
		}
		publication.parentThreadID = previous.ThreadID
	}
	var contextText strings.Builder
	contextHistory := appendVerifiedCommentContext(history.Threads, evidence, selected)
	contextSourceID := evidence.CommentID
	if publication.skipSourceMessage {
		contextSourceID = ""
	}
	if req.ResumeSessionID != "" {
		req.Prompt = resumedFollowupPrompt(publication.Instruction, selected, CreateAIAgentTaskThreadMessageRequest{SourceMessageID: contextSourceID}, contextHistory, since)
		return nil
	}
	appendTaskConversationContext(&contextText, selected, CreateAIAgentTaskThreadMessageRequest{SourceMessageID: contextSourceID}, contextHistory)
	req.Prompt += contextText.String()
	return nil
}

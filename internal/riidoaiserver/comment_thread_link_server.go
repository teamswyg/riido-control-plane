package riidoaiserver

import (
	"context"
	"log"
	"strings"
)

// registerCommentThreadLink records the comment conversation under the
// execution's precomputed assignment ID before the execution can emit events.
// It returns the registered ID, or "" when the request has no stable ID or the
// registration failed. A delivery that finds a link already registered adopts
// its parent.
func (s Server) registerCommentThreadLink(ctx context.Context, taskID string, assign AssignRequest, publication *AssignAIAgentTaskRequest) (string, error) {
	registry, ok := s.aiAgent.(commentThreadLinkRegistry)
	assignmentID := commentRequestAssignmentID(taskID, assign)
	if !ok || assignmentID == "" || !s.config.CommentThreadEarlyLink {
		return "", nil
	}
	parent, registered, err := registry.RegisterCommentThreadLink(ctx, taskID, assignmentID, *publication)
	if err != nil && ctx.Err() == nil {
		// The link only lets an early event land in the comment; without it the
		// publication retry still repairs placement, so the request proceeds.
		log.Printf("event=comment_thread_link_register_failed failure_kind=%q error_type=%T", failureKind(ctx, err), err)
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if registered {
		publication.parentThreadID = parent
	}
	return assignmentID, nil
}

// releaseCommentThreadLink drops a link whose execution did not start under it.
// A failed release is logged and left to the link's TTL.
func (s Server) releaseCommentThreadLink(ctx context.Context, assignmentID string) {
	registry, ok := s.aiAgent.(commentThreadLinkRegistry)
	if !ok || assignmentID == "" {
		return
	}
	if err := registry.ReleaseCommentThreadLink(context.WithoutCancel(ctx), assignmentID); err != nil {
		log.Printf("event=comment_thread_link_release_failed failure_kind=%q error_type=%T", failureKind(ctx, err), err)
	}
}

// commentRequestAssignmentID is the durable ID the assignment store derives for
// an identified request, or "" when the request has no request ID.
func commentRequestAssignmentID(taskID string, assign AssignRequest) string {
	assign.RequestID = strings.TrimSpace(assign.RequestID)
	assign.AgentID = strings.TrimSpace(assign.AgentID)
	if assign.RequestID == "" {
		return ""
	}
	return identifiedAssignmentID(strings.TrimSpace(taskID), assign)
}

// reuseOwnCommentExecution handles a retry whose execution an early runtime
// event already placed in the conversation. That execution exists, so the retry
// keeps the parent chosen first instead of treating it, or a later turn that
// chose it as parent, as a previous turn.
func reuseOwnCommentExecution(rows []AIAgentTaskThreadHistoryRecord, taskID string, publication *AssignAIAgentTaskRequest, assign AssignRequest) bool {
	own := commentRequestAssignmentID(taskID, assign)
	for _, row := range rows {
		if own != "" && row.AssignmentID == own && row.TaskID == taskID && row.ConversationID == publication.conversationID {
			publication.parentThreadID = row.ParentThreadID
			return true
		}
	}
	return false
}

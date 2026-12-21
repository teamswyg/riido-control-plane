package riidoaiserver

import (
	"context"
	"strings"
	"time"
)

const pendingCommentThreadLinkTTL = 24 * time.Hour // bounds links never published

// A comment execution's assignment ID is derived from its request before it
// starts. Registering the comment link first lets a runtime event that arrives
// before publication create its thread inside the comment conversation.
type pendingCommentThreadLink struct {
	TaskID            string             `json:"task_id"`
	AgentID           string             `json:"agent_id"`
	ConversationID    string             `json:"conversation_id"`
	SourceCommentID   string             `json:"source_comment_id"`
	SourceMessageID   string             `json:"source_message_id"`
	ParentThreadID    string             `json:"parent_thread_id,omitempty"`
	CommentInvocation *CommentInvocation `json:"comment_invocation,omitempty"`
	RegisteredAt      time.Time          `json:"registered_at"`
}

type commentThreadLinkRegistry interface {
	RegisterCommentThreadLink(ctx context.Context, taskID, assignmentID string, req AssignAIAgentTaskRequest) error
	ReleaseCommentThreadLink(ctx context.Context, assignmentID string) error
}

func newPendingCommentThreadLink(taskID string, req AssignAIAgentTaskRequest, now time.Time) (pendingCommentThreadLink, bool) {
	link := pendingCommentThreadLink{
		TaskID:            strings.TrimSpace(taskID),
		AgentID:           strings.TrimSpace(req.AgentID),
		ConversationID:    strings.TrimSpace(req.conversationID),
		SourceCommentID:   strings.TrimSpace(req.SourceCommentID),
		SourceMessageID:   strings.TrimSpace(req.SourceMessageID),
		ParentThreadID:    strings.TrimSpace(req.parentThreadID),
		CommentInvocation: copyCommentInvocation(req.commentInvocation),
		RegisteredAt:      now.UTC(),
	}
	if link.SourceMessageID == "" {
		link.SourceMessageID = link.SourceCommentID
	}
	ok := link.TaskID != "" && link.AgentID != "" && link.ConversationID != "" && link.SourceCommentID != "" && link.CommentInvocation != nil
	return link, ok
}

func (s *DevelopmentAIAgentClientStore) RegisterCommentThreadLink(ctx context.Context, taskID, assignmentID string, req AssignAIAgentTaskRequest) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	assignmentID = strings.TrimSpace(assignmentID)
	link, ok := newPendingCommentThreadLink(taskID, req, time.Now())
	if assignmentID == "" || !ok {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prunePendingCommentThreadLinksLocked(link.RegisteredAt)
	if s.pendingCommentThreadLinks == nil {
		s.pendingCommentThreadLinks = map[string]pendingCommentThreadLink{}
	}
	s.pendingCommentThreadLinks[assignmentID] = link
	return nil
}

func (s *DevelopmentAIAgentClientStore) ReleaseCommentThreadLink(ctx context.Context, assignmentID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.releasePendingCommentThreadLinkLocked(strings.TrimSpace(assignmentID))
	return nil
}

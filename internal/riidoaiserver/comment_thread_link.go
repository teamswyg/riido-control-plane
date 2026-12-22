package riidoaiserver

import (
	"context"
	"slices"
	"strings"
	"time"
)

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
	// LegacyConversations are verified pre-canonical conversations the parent
	// may sit in; the thread that consumes the link moves them under it.
	LegacyConversations []string  `json:"legacy_conversations,omitempty"`
	RegisteredAt        time.Time `json:"registered_at"`
}

type commentThreadLinkRegistry interface {
	RegisterCommentThreadLink(ctx context.Context, taskID, assignmentID string, req AssignAIAgentTaskRequest) (string, bool, error)
	ReleaseCommentThreadLink(ctx context.Context, assignmentID string) error
}

func newPendingCommentThreadLink(taskID string, req AssignAIAgentTaskRequest, now time.Time) (pendingCommentThreadLink, bool) {
	link := pendingCommentThreadLink{
		TaskID:              strings.TrimSpace(taskID),
		AgentID:             strings.TrimSpace(req.AgentID),
		ConversationID:      strings.TrimSpace(req.conversationID),
		SourceCommentID:     strings.TrimSpace(req.SourceCommentID),
		SourceMessageID:     strings.TrimSpace(req.SourceMessageID),
		ParentThreadID:      strings.TrimSpace(req.parentThreadID),
		CommentInvocation:   copyCommentInvocation(req.commentInvocation),
		RegisteredAt:        now.UTC(),
		LegacyConversations: slices.Clone(req.legacyCommentConversations),
	}
	if link.SourceMessageID == "" {
		link.SourceMessageID = link.SourceCommentID
	}
	ok := link.TaskID != "" && link.AgentID != "" && link.ConversationID != "" && link.SourceCommentID != "" && link.CommentInvocation != nil
	return link, ok
}

// RegisterCommentThreadLink keeps the first link registered for an assignment,
// so a duplicate delivery cannot move the reply to another parent. It returns
// the registered link's parent, which the caller adopts.
func (s *DevelopmentAIAgentClientStore) RegisterCommentThreadLink(ctx context.Context, taskID, assignmentID string, req AssignAIAgentTaskRequest) (string, bool, error) {
	if err := ctx.Err(); err != nil {
		return "", false, err
	}
	assignmentID = strings.TrimSpace(assignmentID)
	link, ok := newPendingCommentThreadLink(taskID, req, time.Now())
	if assignmentID == "" || !ok {
		return "", false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.admitCommentThreadLinkLocked(assignmentID, link.RegisteredAt) {
		return "", false, nil
	}
	if existing, found := s.pendingCommentThreadLinks[assignmentID]; found {
		return existing.ParentThreadID, true, nil
	}
	s.pendingCommentThreadLinks[assignmentID] = link
	return link.ParentThreadID, true, nil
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

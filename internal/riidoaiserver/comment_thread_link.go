package riidoaiserver

import (
	"context"
	"strings"
	"time"
)

// pendingCommentThreadLinkTTL bounds links whose execution never published.
const pendingCommentThreadLinkTTL = 24 * time.Hour

// A comment execution's assignment ID is derived from its request before the
// execution starts. Registering the comment link first lets a runtime event that
// arrives before publication create its thread inside the comment conversation,
// instead of as a separate top-level thread repaired only by an outbox retry.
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

func (s *DevelopmentAIAgentClientStore) releasePendingCommentThreadLinkLocked(assignmentID string) {
	delete(s.pendingCommentThreadLinks, assignmentID)
}

func (s *DevelopmentAIAgentClientStore) prunePendingCommentThreadLinksLocked(now time.Time) {
	for id, link := range s.pendingCommentThreadLinks {
		if now.Sub(link.RegisteredAt) > pendingCommentThreadLinkTTL {
			delete(s.pendingCommentThreadLinks, id)
		}
	}
}

func (s *DevelopmentAIAgentClientStore) pendingCommentThreadLinkLocked(thread AIAgentTaskThreadRecord) (pendingCommentThreadLink, bool) {
	link, ok := s.pendingCommentThreadLinks[thread.AssignmentID]
	if !ok || link.TaskID != thread.TaskID || link.AgentID != thread.AgentID {
		return pendingCommentThreadLink{}, false
	}
	return link, true
}

// applyPendingCommentThreadLinkLocked places a thread created from a runtime
// event inside the comment conversation registered for its assignment.
func (s *DevelopmentAIAgentClientStore) applyPendingCommentThreadLinkLocked(thread *AIAgentTaskThreadRecord) {
	link, ok := s.pendingCommentThreadLinkLocked(*thread)
	if !ok {
		return
	}
	thread.ConversationID = link.ConversationID
	thread.SourceCommentID = link.SourceCommentID
	thread.SourceMessageID = link.SourceMessageID
	thread.ParentThreadID = link.ParentThreadID
	thread.CommentInvocation = copyCommentInvocation(link.CommentInvocation)
}

// pendingCommentThreadLinkPublishesLocked reports whether the publication for
// req still has to finish a thread that an early runtime event linked already.
func (s *DevelopmentAIAgentClientStore) pendingCommentThreadLinkPublishesLocked(thread AIAgentTaskThreadRecord, req AssignAIAgentTaskRequest) bool {
	link, ok := s.pendingCommentThreadLinkLocked(thread)
	return ok && thread.AssignmentID == req.AssignmentID &&
		thread.ConversationID == link.ConversationID && link.ConversationID == req.conversationID &&
		thread.SourceCommentID == link.SourceCommentID && link.SourceCommentID == req.SourceCommentID
}

func clonePendingCommentThreadLinks(input map[string]pendingCommentThreadLink) map[string]pendingCommentThreadLink {
	if len(input) == 0 {
		return nil
	}
	result := make(map[string]pendingCommentThreadLink, len(input))
	for id, link := range input {
		link.CommentInvocation = copyCommentInvocation(link.CommentInvocation)
		result[id] = link
	}
	return result
}

func (s *PersistentAIAgentClientStore) RegisterCommentThreadLink(ctx context.Context, taskID, assignmentID string, req AssignAIAgentTaskRequest) error {
	return s.mutateCommentThreadLink(ctx, func() error {
		return s.DevelopmentAIAgentClientStore.RegisterCommentThreadLink(ctx, taskID, assignmentID, req)
	})
}

func (s *PersistentAIAgentClientStore) ReleaseCommentThreadLink(ctx context.Context, assignmentID string) error {
	return s.mutateCommentThreadLink(ctx, func() error {
		return s.DevelopmentAIAgentClientStore.ReleaseCommentThreadLink(ctx, assignmentID)
	})
}

func (s *PersistentAIAgentClientStore) mutateCommentThreadLink(ctx context.Context, mutate func() error) error {
	if err := s.operationMu.lockContext(ctx); err != nil {
		return err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return err
	}
	if err := mutate(); err != nil {
		return err
	}
	return s.saveSnapshot(ctx)
}

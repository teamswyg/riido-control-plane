package riidoaiserver

import (
	"context"
	"strings"
	"time"
)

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
	if !s.commentThreadLinkFitsLocked(assignmentID, link) {
		return "", false, nil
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

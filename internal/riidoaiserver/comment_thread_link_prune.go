package riidoaiserver

import "time"

const (
	pendingCommentThreadLinkTTL         = 24 * time.Hour     // links no thread used
	pendingCommentThreadLinkConsumedTTL = 7 * 24 * time.Hour // linked threads never published
	// maxPendingCommentThreadLinks keeps the one links item far below the
	// DynamoDB item limit. Past it a request runs unlinked, and the existing
	// publication retry repairs its thread as before.
	maxPendingCommentThreadLinks = 256
)

// A consumed link is still bounded, by a longer TTL, for a publication that can
// never finish (for example, its source comment was deleted).
func (s *DevelopmentAIAgentClientStore) prunePendingCommentThreadLinksLocked(now time.Time) {
	for id, link := range s.pendingCommentThreadLinks {
		ttl := pendingCommentThreadLinkTTL
		if _, consumed := s.taskThreadForAssignmentLocked(link.TaskID, link.AgentID, id); consumed {
			ttl = pendingCommentThreadLinkConsumedTTL
		}
		if now.Sub(link.RegisteredAt) > ttl {
			delete(s.pendingCommentThreadLinks, id)
		}
	}
}

// admitCommentThreadLinkLocked prunes expired links and reports whether one
// more link fits under maxPendingCommentThreadLinks.
func (s *DevelopmentAIAgentClientStore) admitCommentThreadLinkLocked(assignmentID string, now time.Time) bool {
	s.prunePendingCommentThreadLinksLocked(now)
	if _, replacing := s.pendingCommentThreadLinks[assignmentID]; !replacing && len(s.pendingCommentThreadLinks) >= maxPendingCommentThreadLinks {
		return false
	}
	if s.pendingCommentThreadLinks == nil {
		s.pendingCommentThreadLinks = map[string]pendingCommentThreadLink{}
	}
	return true
}

package riidoaiserver

import "time"

const (
	pendingCommentThreadLinkTTL         = 24 * time.Hour     // links no thread used
	pendingCommentThreadLinkConsumedTTL = 7 * 24 * time.Hour // linked threads never published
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

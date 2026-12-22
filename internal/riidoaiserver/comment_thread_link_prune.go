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

// commentThreadLinkFitsLocked reports whether the links part still fits one
// snapshot item with link added; legacy conversation lists can fill the item
// before the count cap. A request that does not fit runs unlinked.
func (s *DevelopmentAIAgentClientStore) commentThreadLinkFitsLocked(assignmentID string, link pendingCommentThreadLink) bool {
	links := clonePendingCommentThreadLinks(s.pendingCommentThreadLinks)
	if links == nil {
		links = map[string]pendingCommentThreadLink{}
	}
	links[assignmentID] = link
	part, err := encodeDynamoDBAIAgentClientSnapshotPart(dynamoDBAIAgentClientSnapshotPartCommentThreadLinks, links)
	return err == nil && len(part.gzip) <= snapshotItemBudget
}

package riidoaiserver

import "slices"

func (s *DevelopmentAIAgentClientStore) releasePendingCommentThreadLinkLocked(assignmentID string) {
	delete(s.pendingCommentThreadLinks, assignmentID)
}

// releaseReplayedCommentThreadLinkLocked clears a link a duplicate delivery
// registered after the first delivery had published the request.
func (s *DevelopmentAIAgentClientStore) releaseReplayedCommentThreadLinkLocked(assignmentID string, published bool) {
	if published {
		s.releasePendingCommentThreadLinkLocked(assignmentID)
	}
}

// prunePendingCommentThreadLinksLocked drops only links no thread consumed: a
// linked thread still owes its publication, which the link marks as unfinished.
// ownsPendingCommentThreadLinkLocked reports that an exact assignment has its
// own registered comment, so its first update must not reuse another thread.
func (s *DevelopmentAIAgentClientStore) ownsPendingCommentThreadLinkLocked(taskID, agentID, assignmentID string) bool {
	_, ok := s.pendingCommentThreadLinkLocked(AIAgentTaskThreadRecord{TaskID: taskID, AgentID: agentID, AssignmentID: assignmentID})
	return ok
}

func (s *DevelopmentAIAgentClientStore) pendingCommentThreadLinkLocked(thread AIAgentTaskThreadRecord) (pendingCommentThreadLink, bool) {
	if s.stagedClientEvents != nil {
		s.stagedClientEvents.consultedLinks = true
	}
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
	s.adoptLegacyCommentConversationsLocked(thread.TaskID, link.publication())
}

// pendingCommentThreadLinkPublishesLocked reports whether the publication for
// req still has to finish a thread that an early runtime event linked already.
// After the link expires, the thread itself still shows the publication owed:
// it is linked to this request but has no requester yet.
func (s *DevelopmentAIAgentClientStore) pendingCommentThreadLinkPublishesLocked(thread AIAgentTaskThreadRecord, req AssignAIAgentTaskRequest) bool {
	if req.conversationID == "" || thread.AssignmentID != req.AssignmentID ||
		thread.ConversationID != req.conversationID || thread.SourceCommentID != req.SourceCommentID {
		return false
	}
	if link, ok := s.pendingCommentThreadLinkLocked(thread); ok {
		return link.ConversationID == req.conversationID && link.SourceCommentID == req.SourceCommentID
	}
	return thread.RequestedBy == ""
}

func clonePendingCommentThreadLinks(input map[string]pendingCommentThreadLink) map[string]pendingCommentThreadLink {
	if len(input) == 0 {
		return nil
	}
	result := make(map[string]pendingCommentThreadLink, len(input))
	for id, link := range input {
		link.CommentInvocation = copyCommentInvocation(link.CommentInvocation)
		link.LegacyConversations = slices.Clone(link.LegacyConversations)
		result[id] = link
	}
	return result
}

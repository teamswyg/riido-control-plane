package riidoaiserver

import "slices"

// publication is the conversation placement the link's request agreed on.
func (link pendingCommentThreadLink) publication() AssignAIAgentTaskRequest {
	return AssignAIAgentTaskRequest{conversationID: link.ConversationID, parentThreadID: link.ParentThreadID, legacyCommentConversations: slices.Clone(link.LegacyConversations)}
}

// adoptPendingCommentThreadPlacementLocked gives a publication the parent and
// legacy conversations its registered link agreed on. A durable retry that
// skipped history lookup then places the first thread exactly as a runtime
// event would have.
func (s *DevelopmentAIAgentClientStore) adoptPendingCommentThreadPlacementLocked(taskID, agentID string, req *AssignAIAgentTaskRequest) {
	link, ok := s.pendingCommentThreadLinkLocked(AIAgentTaskThreadRecord{TaskID: taskID, AgentID: agentID, AssignmentID: req.AssignmentID})
	if !ok || req.conversationID == "" || link.ConversationID != req.conversationID {
		return
	}
	agreed := link.publication()
	req.parentThreadID = agreed.parentThreadID
	if len(req.legacyCommentConversations) == 0 {
		req.legacyCommentConversations = agreed.legacyCommentConversations
	}
}

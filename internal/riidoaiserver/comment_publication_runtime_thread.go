package riidoaiserver

// Runtime events may arrive after durable assignment creation but before the
// comment projection commits. Complete that projection when the outbox retries;
// keep the existing execution, result and any explicit membership removal.
func (s *DevelopmentAIAgentClientStore) restoreRuntimeThreadCommentPublicationLocked(
	principal AuthorizationResult,
	agent AgentClientRecord,
	thread AIAgentTaskThreadRecord,
	req AssignAIAgentTaskRequest,
) AIAgentTaskThreadRecord {
	unlinked := thread.SourceCommentID == "" && thread.SourceMessageID == "" &&
		(thread.ConversationID == "" || thread.ConversationID == thread.ThreadID)
	// A matching pending link authorizes completion whatever run ID the daemon
	// reported; an unlinked thread must carry the run derived from the request.
	if req.commentInvocation == nil || req.conversationID == "" || req.SourceCommentID == "" ||
		(!s.pendingCommentThreadLinkPublishesLocked(thread, req) && (!unlinked || thread.RunID != "run-"+req.AssignmentID)) {
		return thread
	}
	// An early runtime event may have linked the thread already; the publication
	// still owes its requester, source message and membership exactly once.
	s.releasePendingCommentThreadLinkLocked(req.AssignmentID)
	s.adoptLegacyCommentConversationsLocked(thread.TaskID, req)
	if unlinked { // A linked thread keeps its first parent and any handoff outcome.
		thread.ConversationID = req.conversationID
		thread.SourceCommentID = req.SourceCommentID
		thread.SourceMessageID = req.SourceMessageID
		if thread.SourceMessageID == "" {
			thread.SourceMessageID = req.SourceCommentID
		}
		thread.ParentThreadID = req.parentThreadID
		thread.CommentInvocation = copyCommentInvocation(req.commentInvocation)
	}
	for i := range s.taskThreads[thread.TaskID] {
		if s.taskThreads[thread.TaskID][i].ThreadID == thread.ThreadID {
			s.taskThreads[thread.TaskID][i] = thread
			break
		}
	}
	if _, exists := s.taskAgentMemberships[thread.TaskID][thread.AgentID]; !exists {
		s.assignTaskAgentMemberLocked(thread.TaskID, agent)
	}
	response := actionResponseFromThread(thread, principal.WorkspaceID)
	if !req.skipSourceMessage {
		s.appendThreadUserMessageLocked(response, principal, req.Instruction, req.SourceCommentID, req.sourceMessageObservedAt)
	}
	s.recordTaskThreadRequesterLocked(thread.TaskID, thread.ThreadID, principal.PrincipalID)
	return thread
}

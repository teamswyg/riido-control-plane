package riidoaiserver

import "strings"

// Source identity comes from verified comment evidence, independently of whether
// conversation history is available while an already-created run is repaired.
func bindCommentConversationSource(evidence verifiedCommentDelivery, publication *AssignAIAgentTaskRequest) {
	root := strings.TrimSpace(evidence.RootCommentID)
	if root == "" {
		root = evidence.CommentID
	} // Rolling compatibility with old evidence services.
	publication.conversationID = "comment:" + root
	if evidence.directConversationID != "" {
		publication.conversationID = evidence.directConversationID
		if call := publication.commentInvocation; call != nil {
			publication.parentThreadID = call.OriginThreadID
		}
	}
	publication.sourceMessageObservedAt = evidence.CommentCreatedAt
	for _, message := range evidence.ConversationMessages {
		if message.ID == evidence.CommentID && publication.sourceMessageObservedAt.IsZero() {
			publication.sourceMessageObservedAt = message.CreatedAt
			break
		}
	}
}

package riidoaiserver

import "strings"

func (in cliAgentExecution) requestID() string {
	return "personal-cli:" + in.Action + ":" + in.Key
}

// Check at both lookup and publication, since another replica can have
// committed this key between preparing a request and saving its result.
func (s *DevelopmentAIAgentClientStore) readTaskRequestReceiptLocked(key string, principal AuthorizationResult, in *cliAgentExecution) (AIAgentTaskActionResponse, bool, error) {
	receipt, found := s.taskRequestReceipts[key]
	if !found || key == "" {
		return AIAgentTaskActionResponse{}, false, nil
	}
	if in != nil {
		matches := receipt.CLIContentDigest == in.target().ContentDigest
		if receipt.CLIContentDigest == "" {
			matches = in.matchesLegacyMessage(key, principal.PrincipalID, receipt, s.taskThreadMessages[receipt.ThreadID])
		}
		if !matches {
			return AIAgentTaskActionResponse{}, false, ErrAIAgentTaskThreadConflict
		}
	}
	return receipt.AIAgentTaskActionResponse, true, nil
}

// Before content digests, starts and replies persisted a trimmed user message.
// Match only the message belonging to this request, never a later instruction
// in the same run. Stops had no receipt, so cannot be recovered this way.
func (in cliAgentExecution) matchesLegacyMessage(key, actor string, receipt taskRequestReceipt, messages []AIAgentTaskThreadHistoryMessage) bool {
	var source string
	switch in.Action {
	case "agent-start":
	case "agent-send":
		source = "thread-message:" + key
	default:
		return false
	}
	for _, msg := range messages {
		if msg.Role == AIAgentTaskThreadMessageRoleUser && msg.AssignmentID == receipt.AssignmentID && msg.RunID == receipt.RunID && msg.AuthorPrincipalID == actor && msg.SourceMessageID == source {
			return msg.Body == strings.TrimSpace(in.Message)
		}
	}
	return false
}

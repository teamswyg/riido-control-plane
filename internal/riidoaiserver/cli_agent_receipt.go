package riidoaiserver

import (
	"context"
	"errors"
	"strings"
)

// A continued or inactive run can only return an existing result. Keep the
// original target error if this actor has no matching request to replay.
func (s Server) priorCLIExecution(ctx context.Context, actor AuthorizationResult, in cliAgentExecution, history AIAgentTaskThreadHistoryCollectionResponse, req AssignAIAgentTaskRequest) (AIAgentTaskActionResponse, bool, error) {
	targetErr := in.checkThread(actor.PrincipalID, history)
	if errors.Is(targetErr, ErrAuthorizationForbidden) {
		return AIAgentTaskActionResponse{}, false, targetErr
	}
	switch in.Action {
	case "agent-send":
		// Active threads check for a replay when preparing the reply.
		if !errors.Is(targetErr, errCLIThreadContinued) && !errors.Is(targetErr, errCLIThreadInactive) {
			return AIAgentTaskActionResponse{}, false, targetErr
		}
		req.RequestID = threadMessageRequestID(in.ThreadID, req.RequestID)
	case "agent-stop":
		if targetErr != nil && !errors.Is(targetErr, errCLIThreadInactive) {
			return AIAgentTaskActionResponse{}, false, targetErr
		}
	}
	response, found, err := s.findTaskRequestReceipt(ctx, actor, in.TaskID, req)
	if err != nil || found {
		return response, found, err
	}
	return AIAgentTaskActionResponse{}, false, targetErr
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

package riidoaiserver

import (
	"context"
	"strings"
	"time"
)

// Embed the response to preserve existing snapshot JSON. The binding is never
// part of a client response and is only set by the personal CLI handler.
type taskRequestReceipt struct {
	AIAgentTaskActionResponse
	CLIContentDigest string `json:"cli_content_digest,omitempty"`
}

func taskRequestReceiptKey(principal AuthorizationResult, taskID string, req AssignAIAgentTaskRequest) string {
	if strings.TrimSpace(req.RequestID) == "" {
		return ""
	}
	return identifiedAssignmentID(strings.TrimSpace(taskID), AssignRequest{WorkspaceID: principal.WorkspaceID, AgentID: strings.TrimSpace(req.AgentID), CreatedBy: principal.PrincipalID, RequestID: strings.TrimSpace(req.RequestID)})
}

func cloneTaskRequestReceipts(input map[string]taskRequestReceipt) map[string]taskRequestReceipt {
	result := make(map[string]taskRequestReceipt, len(input))
	for key, value := range input {
		result[key] = value
	}
	return result
}

func (s *DevelopmentAIAgentClientStore) FindTaskRequestReceipt(ctx context.Context, principal AuthorizationResult, taskID string, req AssignAIAgentTaskRequest) (AIAgentTaskActionResponse, bool, error) {
	if err := ctx.Err(); err != nil {
		return AIAgentTaskActionResponse{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.visibleAgent(principal, req.AgentID); !ok {
		return AIAgentTaskActionResponse{}, false, ErrAIAgentNotFound
	}
	response, found, err := s.readTaskRequestReceiptLocked(taskRequestReceiptKey(principal, taskID, req), principal, req.cliExecution)
	if err != nil || req.cliExecution != nil {
		return response, found, err
	}
	if found {
		for _, thread := range s.taskThreads[taskID] {
			if thread.AssignmentID == response.AssignmentID {
				return actionResponseFromThread(thread, principal.WorkspaceID), true, nil
			}
		}
	}
	return response, found, nil
}

func (s *PersistentAIAgentClientStore) FindTaskRequestReceipt(ctx context.Context, principal AuthorizationResult, taskID string, req AssignAIAgentTaskRequest) (AIAgentTaskActionResponse, bool, error) {
	if err := s.operationMu.lockContext(ctx); err != nil {
		return AIAgentTaskActionResponse{}, false, err
	}
	defer s.operationMu.Unlock()
	s.snapshotReloadMu.Lock()
	s.snapshotLastReloadAt = time.Time{}
	s.snapshotReloadMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return AIAgentTaskActionResponse{}, false, err
	}
	return s.DevelopmentAIAgentClientStore.FindTaskRequestReceipt(ctx, principal, taskID, req)
}

func (s *DevelopmentAIAgentClientStore) rememberTaskRequestReceiptLocked(key string, in *cliAgentExecution, response AIAgentTaskActionResponse) AIAgentTaskActionResponse {
	if key != "" {
		if s.taskRequestReceipts == nil {
			s.taskRequestReceipts = map[string]taskRequestReceipt{}
		}
		receipt := taskRequestReceipt{AIAgentTaskActionResponse: response}
		if in != nil {
			receipt.CLIContentDigest = in.target().ContentDigest
		}
		s.taskRequestReceipts[key] = receipt
	}
	return response
}

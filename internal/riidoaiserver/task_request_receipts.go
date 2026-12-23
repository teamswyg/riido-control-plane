package riidoaiserver

import (
	"context"
	"strings"
	"time"
)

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
	// Legacy CLI receipts may need message history for content verification.
	if db, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && db != nil && req.cliExecution == nil && taskID != "" {
		snapshot, found, err := db.loadReadProjection(withTaskRead(ctx, taskID), agentReadReceipt)
		if err != nil {
			return AIAgentTaskActionResponse{}, false, err
		}
		if found {
			view := NewDevelopmentAIAgentClientStore()
			if err := view.restoreSnapshot(snapshot); err != nil {
				return AIAgentTaskActionResponse{}, false, err
			}
			return view.FindTaskRequestReceipt(ctx, principal, taskID, req)
		}
	}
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

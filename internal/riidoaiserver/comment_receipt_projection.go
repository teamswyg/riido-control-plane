package riidoaiserver

import (
	"context"
	"strings"
)

// A new mention only needs the visible agent and committed receipt map.
// On a replay, read the matching task and recheck visibility and receipt
// against that same commit. CLI legacy message matching stays on its own path.
func (s *DynamoDBAIAgentClientSnapshot) findProjectedReceipt(ctx context.Context, principal AuthorizationResult, taskID string, req AssignAIAgentTaskRequest) (AIAgentTaskActionResponse, bool, error) {
	read := func(ctx context.Context, kind aiAgentReadProjection) (AIAgentTaskActionResponse, bool, error) {
		snapshot, found, err := s.loadReadProjection(ctx, kind)
		if err != nil {
			return AIAgentTaskActionResponse{}, false, err
		}
		if !found {
			return AIAgentTaskActionResponse{}, false, errAIAgentSnapshotConflict
		}
		view := NewDevelopmentAIAgentClientStore()
		if err := view.restoreSnapshot(snapshot); err != nil {
			return AIAgentTaskActionResponse{}, false, err
		}
		return view.FindTaskRequestReceipt(ctx, principal, taskID, req)
	}
	if strings.HasPrefix(req.RequestID, "comment:") {
		response, found, err := read(ctx, agentReadReceipt)
		if err != nil || !found {
			return response, found, err
		}
	}
	return read(withTaskRead(ctx, taskID), agentReadReceiptThread)
}

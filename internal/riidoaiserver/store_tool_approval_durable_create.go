package riidoaiserver

import (
	"context"
	"errors"
)

func (s *Store) createDurableToolApproval(ctx context.Context, state *storeState, agentID string, req ToolApprovalRequest) (ToolApprovalRequest, error) {
	for range 3 {
		trial, projection, existing, err := s.loadDurableToolApproval(ctx, req.AssignmentID, req.ApprovalID)
		if err != nil {
			return ToolApprovalRequest{}, err
		}
		approval, err := s.handleCreateToolApproval(&trial, agentID, req)
		if err != nil {
			return ToolApprovalRequest{}, err
		}
		record := storedToolApproval{Request: approval}
		if existing != nil {
			record = *existing
		} else {
			err = s.operationStore.(toolApprovalPersistence).SaveToolApproval(ctx, record, nil, projection)
			if errors.Is(err, errToolApprovalConflict) {
				continue
			}
			if err != nil {
				return ToolApprovalRequest{}, assignmentDependencyFailure(err)
			}
		}
		s.installToolApproval(state, record)
		return approval, nil
	}
	return ToolApprovalRequest{}, assignmentDependencyFailure(errToolApprovalConflict)
}

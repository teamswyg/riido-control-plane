package riidoaiserver

import (
	"context"
	"errors"
	"reflect"
)

func (s *Store) decideDurableToolApproval(ctx context.Context, state *storeState, taskID string, decision ToolApprovalDecision) (ToolApprovalResult, *ToolApprovalDecision, error) {
	for range 3 {
		trial, projection, existing, err := s.loadDurableToolApproval(ctx, decision.AssignmentID, decision.ApprovalID)
		if err != nil {
			return ToolApprovalResult{}, nil, err
		}
		result, saved, err := s.handleDecideToolApproval(&trial, taskID, decision)
		if err != nil {
			return ToolApprovalResult{}, nil, err
		}
		record := storedToolApproval{Request: trial.toolApprovals[toolApprovalKey(decision.AssignmentID, decision.ApprovalID)], Decision: saved}
		if existing == nil || !reflect.DeepEqual(record, *existing) {
			err = s.operationStore.(toolApprovalPersistence).SaveToolApproval(ctx, record, existing, projection)
			if errors.Is(err, errToolApprovalConflict) {
				continue
			}
			if err != nil {
				return ToolApprovalResult{}, nil, assignmentDependencyFailure(err)
			}
		}
		s.installToolApproval(state, record)
		return result, saved, nil
	}
	return ToolApprovalResult{}, nil, assignmentDependencyFailure(errToolApprovalConflict)
}

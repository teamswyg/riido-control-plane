package riidoaiserver

import (
	"context"
	"errors"
)

func (s *Store) readDurableToolApproval(ctx context.Context, state *storeState, agentID, assignmentID, approvalID string) toolApprovalDecisionResult {
	for range 3 {
		trial, projection, existing, err := s.loadDurableToolApproval(ctx, assignmentID, approvalID)
		if err != nil {
			return toolApprovalDecisionResult{err: err}
		}
		result, decision, approval, mutated, err := s.handleReadToolApproval(&trial, agentID, assignmentID, approvalID)
		if err != nil {
			return toolApprovalDecisionResult{err: err}
		}
		record := storedToolApproval{Request: approval, Decision: decision}
		if mutated {
			err = s.operationStore.(toolApprovalPersistence).SaveToolApproval(ctx, record, existing, projection)
			if errors.Is(err, errToolApprovalConflict) {
				continue
			}
			if err != nil {
				return toolApprovalDecisionResult{err: assignmentDependencyFailure(err)}
			}
		}
		s.installToolApproval(state, record)
		return toolApprovalDecisionResult{approval: approval, result: result, decision: decision, mutated: mutated}
	}
	return toolApprovalDecisionResult{err: assignmentDependencyFailure(errToolApprovalConflict)}
}

package riidoaiserver

import (
	"context"
	"fmt"
	"reflect"
	"strings"
)

func (s *Store) loadDurableToolApproval(ctx context.Context, assignmentID, approvalID string) (storeState, AssignmentProjection, *storedToolApproval, error) {
	trial := newStoreState()
	assignmentID, approvalID = strings.TrimSpace(assignmentID), strings.TrimSpace(approvalID)
	projection, found, err := s.operationStore.(AssignmentProjectionReader).LoadAssignmentProjection(ctx, assignmentID)
	if err != nil {
		return trial, projection, nil, assignmentDependencyFailure(err)
	}
	if !found {
		return trial, projection, nil, fmt.Errorf("assignment %s not found", assignmentID)
	}
	trial.assignments[assignmentID] = projection.Assignment
	record, found, err := s.operationStore.(toolApprovalPersistence).LoadToolApproval(ctx, projection.Assignment.TaskID, assignmentID, approvalID)
	if err != nil || !found {
		return trial, projection, nil, assignmentDependencyFailure(err)
	}
	if record.Request.AgentID != projection.Assignment.AgentID {
		return trial, projection, nil, fmt.Errorf("tool approval agent does not match assignment")
	}
	s.installToolApproval(&trial, record)
	return trial, projection, &record, nil
}

func (s *Store) installToolApproval(state *storeState, record storedToolApproval) {
	key := toolApprovalKey(record.Request.AssignmentID, record.Request.ApprovalID)
	previous, found := state.toolApprovals[key]
	changed := !found || !reflect.DeepEqual(previous, record.Request)
	state.toolApprovals[key] = record.Request
	delete(state.toolApprovalDecisions, key)
	if record.Decision != nil {
		state.toolApprovalDecisions[key] = *record.Decision
	}
	if changed {
		s.signalToolApprovalWaiters(state, key)
	}
}

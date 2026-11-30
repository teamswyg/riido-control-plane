package riidoaiserver

import (
	"context"
	"reflect"
	"testing"
)

type durableApprovalTestOperations struct {
	*conditionalTestOperations
	approvals    map[string]storedToolApproval
	approvalErr  error
	cancelOnSave bool
}

func newDurableApprovalTestOperations(t *testing.T) *durableApprovalTestOperations {
	t.Helper()
	ops, _ := lifecycleACKFixture(t, AssignmentRunning)
	return &durableApprovalTestOperations{conditionalTestOperations: ops, approvals: map[string]storedToolApproval{}}
}

func (s *durableApprovalTestOperations) LoadToolApproval(_ context.Context, taskID, assignmentID, approvalID string) (storedToolApproval, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, found := s.approvals[toolApprovalKey(assignmentID, approvalID)]
	return record, found && record.Request.TaskID == taskID, s.approvalErr
}

func (s *durableApprovalTestOperations) ListStoredToolApprovals(_ context.Context, taskID string) ([]storedToolApproval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var records []storedToolApproval
	for _, record := range s.approvals {
		if record.Request.TaskID == taskID {
			records = append(records, record)
		}
	}
	return records, s.approvalErr
}

func (s *durableApprovalTestOperations) SaveToolApproval(_ context.Context, record storedToolApproval, expected *storedToolApproval, projection AssignmentProjection) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.approvalErr != nil {
		return s.approvalErr
	}
	if s.cancelOnSave {
		s.cancelOnSave = false
		s.projection.Assignment.State = AssignmentCancelled
		s.projection.LastEventSeq++
	}
	if projection.Assignment.State != s.projection.Assignment.State || projection.LastEventSeq != s.projection.LastEventSeq {
		return errToolApprovalConflict
	}
	key := toolApprovalKey(record.Request.AssignmentID, record.Request.ApprovalID)
	previous, found := s.approvals[key]
	if (expected == nil && found) || (expected != nil && (!found || !reflect.DeepEqual(previous, *expected))) {
		return errToolApprovalConflict
	}
	s.approvals[key] = record
	return nil
}

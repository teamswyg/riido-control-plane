package riidoaiserver

import "context"

// Persist projections as the real operation store does, including repair CAS.
func (s *runtimeFakeActiveLeaseOperationStore) SaveAssignmentOperation(ctx context.Context, r AssignmentOperationRecord) error {
	if r.ExpectedProjection != nil {
		current, ok := s.projections[r.AssignmentID]
		if !ok || current.LastEventSeq != r.ExpectedProjection.LastEventSeq || current.Assignment.State != r.ExpectedProjection.Assignment.State {
			return errAssignmentProjectionConflict
		}
	}
	if err := s.runtimeFakeAssignmentOperationStore.SaveAssignmentOperation(ctx, r); err != nil {
		return err
	}
	if s.projections == nil {
		s.projections = map[string]AssignmentProjection{}
	}
	s.projections[r.AssignmentID] = AssignmentProjection{Assignment: r.Assignment, LastEventSeq: assignmentOperationLastEventSeq(r)}
	return nil
}

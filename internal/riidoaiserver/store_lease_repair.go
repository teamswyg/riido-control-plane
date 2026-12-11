package riidoaiserver

import (
	"context"
	"time"
)

// A missing lease can mean another replica already committed a terminal event.
// Repair against that durable projection, and publish only after the CAS wins.
// saved also covers a terminal/no-op read: callers must not append a second
// unconditional operation from their stale local copy.
func (s *Store) repairExpiredAssignment(state *storeState, assignment Assignment, message string, metadata map[string]string) (result Assignment, saved bool, err error) {
	if _, ok := s.operationStore.(AssignmentProjectionReader); !ok {
		return s.failStaleAssignmentWithMessage(state, assignment, message, metadata), false, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result, err = s.mutateDurableAssignment(ctx, state, assignment.ID, AssignmentOperationAgentEvent, func(quiet *Store, trial *storeState) (Assignment, error) {
		current := trial.assignments[assignment.ID]
		if !assignmentHoldsActiveLease(current.State) {
			return current, nil
		}
		expired, err := quiet.assignmentActiveLeaseExpired(trial, current, quiet.now())
		if err != nil || !expired {
			return trial.assignments[current.ID], err
		}
		return quiet.failStaleAssignmentWithMessage(trial, current, message, metadata), nil
	})
	return result, true, err
}

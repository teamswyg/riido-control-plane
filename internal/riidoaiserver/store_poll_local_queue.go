package riidoaiserver

import (
	"context"
	"fmt"
)

func (s *Store) pollLocalQueue(ctx context.Context, state *storeState, assignIDs []string, count bool, response PollResponse) (PollResponse, bool, *Assignment, AssignmentOperationType, error) {
	for _, id := range assignIDs {
		assignment := state.assignments[id]
		if assignment.State.Code() != AssignmentStateCodeQueued {
			continue
		}
		if err := s.repairQueuedAssignmentBlockerForClaim(state, &assignment); err != nil {
			return PollResponse{}, false, nil, "", err
		}
		if !assignmentBlockerCleared(state, assignment) {
			continue
		}
		now := s.now()
		assignment.BlockedByAssignmentID = ""
		assignment.State = AssignmentLeased
		assignment.LeaseToken = fmt.Sprintf("%s:%d", assignment.ID, now.UnixNano())
		assignment.UpdatedAt = now
		if claim := newExecutionClaim(ctx, assignment); claim != nil {
			if err := rememberExecutionClaim(state, claim); err != nil {
				return PollResponse{}, false, nil, "", err
			}
		}
		state.assignments[id] = assignment
		s.appendEvent(state, assignment.TaskID, assignment.ID, assignment.AgentID, EventAssignmentLeased, assignment.State, "", map[string]string{"lease_token": assignment.LeaseToken}, now)
		response.Action = PollStart
		response.Assignment = copyAssignment(assignment)
		recordPollAction(state, response.Action, count)
		return response, false, nil, "", nil
	}
	recordPollAction(state, response.Action, count)
	return response, false, nil, "", nil
}

// A different replica may have completed this execution and removed its
// lease while our local copy is still inside the lease grace period.
func (s *Store) refreshPollTerminal(ctx context.Context, state *storeState, local Assignment) (bool, error) {
	reader, ok := s.operationStore.(AssignmentProjectionReader)
	if !ok {
		return false, nil
	}
	projection, found, err := reader.LoadAssignmentProjection(ctx, local.ID)
	if err != nil {
		return false, err
	}
	current := projection.Assignment
	if !found || current.ID != local.ID || current.AgentID != local.AgentID || !isTerminal(current.State) {
		return false, nil
	}
	applyAssignmentProjectionToState(state, projection)
	return true, nil
}

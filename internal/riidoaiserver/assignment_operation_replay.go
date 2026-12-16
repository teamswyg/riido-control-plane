package riidoaiserver

import (
	"sort"
	"strconv"
)

func stateFromAssignmentOperations(records []AssignmentOperationRecord) (storeState, error) {
	// Sort references so replay does not duplicate the entire journal or mutate its caller.
	ordered := make([]*AssignmentOperationRecord, len(records))
	for i := range records {
		ordered[i] = &records[i]
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		leftSeq := assignmentOperationLastEventSeq(*ordered[i])
		rightSeq := assignmentOperationLastEventSeq(*ordered[j])
		if leftSeq != rightSeq {
			return leftSeq < rightSeq
		}
		if !ordered[i].RecordedAt.Equal(ordered[j].RecordedAt) {
			return ordered[i].RecordedAt.Before(ordered[j].RecordedAt)
		}
		return ordered[i].OperationID < ordered[j].OperationID
	})

	state := newStoreState()
	seenEvents := map[string]bool{}
	for _, entry := range ordered {
		record := *entry
		if err := validateAssignmentOperationRecord(record); err != nil {
			return storeState{}, err
		}
		if err := rememberExecutionClaim(&state, record.ExecutionClaim); err != nil {
			return storeState{}, err
		}
		for _, event := range record.Events {
			eventKey := assignmentOperationEventReplayKey(event)
			if seenEvents[eventKey] {
				continue
			}
			seenEvents[eventKey] = true
			state.events[event.TaskID] = append(state.events[event.TaskID], event)
			if event.Seq > state.nextEventSeq {
				state.nextEventSeq = event.Seq
			}
			if event.AssignmentID != "" && event.State != "" {
				assignment := state.assignments[event.AssignmentID]
				if assignment.ID != "" {
					assignment.State = event.State
					if !event.At.IsZero() {
						assignment.UpdatedAt = event.At
					}
					state.assignments[assignment.ID] = assignment
				}
			}
		}
		state.assignments[record.Assignment.ID] = *copyAssignment(record.Assignment)
		if seq := assignmentSequence(record.Assignment.ID); seq > state.nextAssignmentSeq {
			state.nextAssignmentSeq = seq
		}
	}
	for taskID := range state.events {
		sort.Slice(state.events[taskID], func(i, j int) bool {
			return state.events[taskID][i].Seq < state.events[taskID][j].Seq
		})
	}
	rebuildAssignmentIndexes(&state)
	rebuildStateMetricsFromHistory(&state)
	return state, nil
}

func assignmentOperationEventReplayKey(event TaskEvent) string {
	return event.TaskID + "\x00" + strconv.FormatInt(event.Seq, 10)
}

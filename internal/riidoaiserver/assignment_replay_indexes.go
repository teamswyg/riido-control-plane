package riidoaiserver

import "sort"

func rebuildAssignmentIndexes(state *storeState) {
	state.tasks = map[string]taskRecord{}
	state.agentAssignments = map[string][]string{}
	assignments := make([]Assignment, 0, len(state.assignments))
	for _, assignment := range state.assignments {
		assignments = append(assignments, assignment)
	}
	sort.Slice(assignments, func(i, j int) bool {
		if !assignments[i].CreatedAt.Equal(assignments[j].CreatedAt) {
			return assignments[i].CreatedAt.Before(assignments[j].CreatedAt)
		}
		return assignments[i].ID < assignments[j].ID
	})
	for _, assignment := range assignments {
		state.agentAssignments[assignment.AgentID] = append(state.agentAssignments[assignment.AgentID], assignment.ID)
		task := state.tasks[assignment.TaskID]
		current := state.assignments[task.currentAssignmentID]
		if task.id == "" || assignmentIsNewer(assignment, current) {
			state.tasks[assignment.TaskID] = taskRecord{
				id:                  assignment.TaskID,
				componentID:         assignment.ComponentID,
				currentAssignmentID: assignment.ID,
			}
		}
	}
}

func assignmentIsNewer(candidate, current Assignment) bool {
	if current.ID == "" {
		return true
	}
	if !candidate.CreatedAt.Equal(current.CreatedAt) {
		return candidate.CreatedAt.After(current.CreatedAt)
	}
	return candidate.ID > current.ID
}

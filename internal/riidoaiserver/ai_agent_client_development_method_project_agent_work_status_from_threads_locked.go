package riidoaiserver

// Only used while the store lock is held. Pointers refer to the current thread slices.
type activeThreadSummary struct {
	count  int
	latest *AIAgentTaskThreadRecord
}

func (a *activeThreadSummary) add(t *AIAgentTaskThreadRecord) {
	a.count++
	if a.latest == nil || t.StartedAt.After(a.latest.StartedAt) ||
		(t.StartedAt.Equal(a.latest.StartedAt) && t.ThreadID > a.latest.ThreadID) {
		a.latest = t
	}
}

func (s *DevelopmentAIAgentClientStore) activeThreadsByAgentLocked() map[string]activeThreadSummary {
	result := make(map[string]activeThreadSummary)
	for _, threads := range s.taskThreads {
		for i := range threads {
			t := &threads[i]
			if !taskThreadHasActiveStream(*t) {
				continue
			}
			a := result[t.AgentID]
			a.add(t)
			result[t.AgentID] = a
		}
	}
	return result
}

func (s *DevelopmentAIAgentClientStore) projectAgentWorkStatusFromThreadsLocked(agent AgentClientRecord) AgentClientRecord {
	var active activeThreadSummary
	for _, threads := range s.taskThreads {
		for i := range threads {
			t := &threads[i]
			if t.AgentID == agent.AgentID && taskThreadHasActiveStream(*t) {
				active.add(t)
			}
		}
	}
	return active.project(agent)
}

func (a activeThreadSummary) project(agent AgentClientRecord) AgentClientRecord {
	agent.AssignedTaskCount = a.count
	agent.Editability = editabilityForAssignedTasks(a.count)
	if a.latest != nil {
		agent.WorkStatus = projectedAgentWorkStatusFromActiveThread(*a.latest)
	} else {
		switch agent.WorkStatus {
		case AgentWorkStatusQueued, AgentWorkStatusRunning, AgentWorkStatusWaitingForUser:
			agent.WorkStatus = AgentWorkStatusIdle
		default:
		}
	}
	return agent
}

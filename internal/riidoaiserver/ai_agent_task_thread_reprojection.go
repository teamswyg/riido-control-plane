package riidoaiserver

import "strings"

func (s *DevelopmentAIAgentClientStore) reprojectAgentsFromTaskThreadsLocked() {
	active := s.activeThreadsByAgentLocked()
	for agentID, agent := range s.agents {
		if strings.TrimSpace(agent.AgentID) == "" {
			agent.AgentID = agentID
		}
		s.agents[agentID] = active[agent.AgentID].project(agent)
	}
}

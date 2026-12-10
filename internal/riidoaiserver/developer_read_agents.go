package riidoaiserver

import "net/http"

func (s Server) writeDeveloperAgents(w http.ResponseWriter, r *http.Request, principal AuthorizationResult, target developerReadTarget) {
	list, err := s.aiAgent.ListAIAgentTaskAssignableAgents(r.Context(), principal, target.task)
	if err != nil || r.Context().Err() != nil {
		writeError(w, http.StatusServiceUnavailable, "developer reads are unavailable")
		return
	}
	entries := make([]AgentDirectoryEntry, 0, len(list.Agents))
	for _, agent := range list.Agents {
		entry := s.agentDirectoryEntry(agent, "")
		entry.Runtime.LastSeenAt = list.agentDaemonLastSeenAt[agent.AgentID]
		entries = append(entries, entry)
	}
	result := developerReadEnvelope(target)
	if target.id != "" {
		for _, entry := range entries {
			if entry.AgentID == target.id {
				result["agent"] = entry
				writeJSON(w, http.StatusOK, result)
				return
			}
		}
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	start, end, next := developerReadPage(len(entries), target.page)
	result["agents"], result["total"], result["next_cursor"] = entries[start:end], len(entries), next
	writeJSON(w, http.StatusOK, result)
}

package riidoaiserver

// restoreAgentReadSnapshot consumes a request-owned, already verified snapshot.
// Roster reads need membership, assignment IDs and live progress timestamps.
// Closed runs never contribute progress to these views. Keep stopping runs for
// stale repair, and leave history, sync and all writer snapshots untouched.
func (s *DevelopmentAIAgentClientStore) restoreAgentReadSnapshot(snapshot AIAgentClientSnapshot, kind aiAgentReadProjection) error {
	switch kind {
	case agentReadBootstrap, agentReadProfiles, agentReadReconcile:
		for _, threads := range snapshot.TaskThreads {
			for i := range threads {
				thread := &threads[i]
				if taskThreadHasActiveStream(*thread) || thread.AssignmentState == AgentAssignmentStateStopping {
					continue
				}
				thread.Lines = nil
				thread.Message = ""
				thread.ResultMessage = ""
			}
		}
	}
	return s.restoreSnapshot(snapshot)
}

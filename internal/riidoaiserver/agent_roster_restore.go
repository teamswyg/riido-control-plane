package riidoaiserver

import "maps"

func isRosterRead(kind aiAgentReadProjection) bool {
	return kind == agentReadBootstrap || kind == agentReadProfiles || kind == agentReadReconcile
}

// Roster reads need membership, assignment IDs and live progress timestamps.
// Keep stopping runs for stale repair. Do not alter history, sync or writers.
func compactRosterThread(thread *AIAgentTaskThreadRecord) {
	if taskThreadHasActiveStream(*thread) || thread.AssignmentState == AgentAssignmentStateStopping {
		return
	}
	thread.Lines = nil
	thread.Message = ""
	thread.ResultMessage = ""
}

// Never mutate the verified source. The same rows can back several readers.
func copyRosterThread(thread AIAgentTaskThreadRecord) AIAgentTaskThreadRecord {
	compactRosterThread(&thread) // also covers legacy snapshots
	return copyReadThread(thread)
}

func copyReadThread(thread AIAgentTaskThreadRecord) AIAgentTaskThreadRecord {
	thread = copyTaskThread(thread)
	if thread.ReactionSourceMessageID != nil {
		id := *thread.ReactionSourceMessageID
		thread.ReactionSourceMessageID = &id
	}
	for i := range thread.Lines {
		thread.Lines[i].MessageArgs = maps.Clone(thread.Lines[i].MessageArgs)
	}
	return thread
}

func (s *DevelopmentAIAgentClientStore) restoreAgentReadSnapshot(snapshot AIAgentClientSnapshot, kind aiAgentReadProjection) error {
	if isRosterRead(kind) {
		return s.restoreSnapshotWithSubscriberMode(snapshot, false, copyRosterThread)
	}
	if kind == agentReadSync {
		return s.restoreSnapshotWithSubscriberMode(snapshot, false, copyReadThread)
	}
	return s.restoreSnapshot(snapshot)
}

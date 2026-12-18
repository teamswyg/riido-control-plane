package riidoaiserver

// Only these projections may bypass the writer snapshot. They never save.
type aiAgentReadProjection uint8

const (
	agentReadProfiles aiAgentReadProjection = iota
	agentReadBootstrap
	agentReadHistory
	agentReadReconcile
	agentReadSync
)

type aiAgentReadPartsContextKey struct{}

func agentReadParts(kind aiAgentReadProjection) []string {
	parts := []string{dynamoDBAIAgentClientSnapshotPartAgents, dynamoDBAIAgentClientSnapshotPartTaskThreads}
	if kind != agentReadReconcile {
		parts = append(parts, dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships)
	}
	if kind == agentReadHistory || kind == agentReadSync {
		parts = append(parts, dynamoDBAIAgentClientSnapshotPartTaskThreadMessages)
	}
	if kind == agentReadBootstrap || kind == agentReadSync {
		parts = append(parts, dynamoDBAIAgentClientSnapshotPartDevices, dynamoDBAIAgentClientSnapshotPartDeviceCredentials, dynamoDBAIAgentClientSnapshotPartDeviceConnections, dynamoDBAIAgentClientSnapshotPartDaemons)
	}
	return parts
}

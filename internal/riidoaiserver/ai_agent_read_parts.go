package riidoaiserver

// Only these projections may bypass the writer snapshot. They never save.
type aiAgentReadProjection uint8

const (
	agentReadProfiles aiAgentReadProjection = iota
	agentReadBootstrap
	agentReadRuntime
	agentReadHistory
	agentReadReconcile
	agentReadSync
	agentReadReceipt
	agentReadReceiptThread
)

type aiAgentReadPartsContextKey struct{}

func agentReadParts(kind aiAgentReadProjection) []string {
	parts := []string{dynamoDBAIAgentClientSnapshotPartAgents}
	if kind == agentReadReceipt || kind == agentReadReceiptThread {
		parts = append(parts, dynamoDBAIAgentClientSnapshotPartTaskRequestReceipts)
		if kind == agentReadReceiptThread {
			parts = append(parts, dynamoDBAIAgentClientSnapshotPartTaskThreads)
		}
		return parts
	}
	if kind != agentReadRuntime {
		parts = append(parts, dynamoDBAIAgentClientSnapshotPartTaskThreads)
		if kind != agentReadReconcile {
			parts = append(parts, dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships)
		}
		if kind == agentReadHistory || kind == agentReadSync {
			parts = append(parts, dynamoDBAIAgentClientSnapshotPartTaskThreadMessages)
		}
	}
	if kind == agentReadRuntime || kind == agentReadBootstrap || kind == agentReadSync {
		parts = append(parts, dynamoDBAIAgentClientSnapshotPartDevices, dynamoDBAIAgentClientSnapshotPartDeviceCredentials, dynamoDBAIAgentClientSnapshotPartDeviceConnections, dynamoDBAIAgentClientSnapshotPartDaemons)
	}
	return parts
}

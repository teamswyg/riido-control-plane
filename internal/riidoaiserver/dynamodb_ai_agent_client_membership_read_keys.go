package riidoaiserver

import "context"

func membershipSnapshotReadKeys(ctx context.Context) []string {
	parts := append([]string{dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships}, onboardingOwnedPartNames...)
	parts = append(parts, dynamoDBAIAgentClientSnapshotPartDeviceConnections)
	parts = append(parts, dynamoDBAIAgentClientSnapshotPartDeviceCredentials, dynamoDBAIAgentClientSnapshotPartDevices)
	// Pending links change without CURRENT's other parts, so a query that raced a
	// link write must take the links item from the same read as its manifest.
	parts = append(parts, dynamoDBAIAgentClientSnapshotPartCommentThreadLinks)
	if fresh, _ := ctx.Value(taskAgentFreshSnapshotContextKey{}).(bool); fresh {
		parts = dynamoDBAIAgentClientSnapshotPartNames
	}
	if heartbeat, _ := ctx.Value(deviceHeartbeatSnapshotContextKey{}).(bool); heartbeat {
		parts = deviceHeartbeatSnapshotParts
	}
	if selected, ok := ctx.Value(aiAgentReadPartsContextKey{}).([]string); ok && len(selected) > 0 {
		parts = selected
	}
	keys := []string{dynamoDBAIAgentClientSnapshotSK}
	for _, part := range parts {
		keys = append(keys, dynamoDBAIAgentClientSnapshotPartSK(part))
	}
	return keys
}

package riidoaiserver

import "context"

type deviceHeartbeatSnapshotContextKey struct{}

var deviceHeartbeatSnapshotParts = []string{
	dynamoDBAIAgentClientSnapshotPartDeviceCredentials,
	dynamoDBAIAgentClientSnapshotPartDevices,
	dynamoDBAIAgentClientSnapshotPartDaemons,
	dynamoDBAIAgentClientSnapshotPartAgents,
}

func (s *DynamoDBAIAgentClientSnapshot) loadDeviceHeartbeatSnapshot(ctx context.Context) (AIAgentClientSnapshot, bool, error) {
	return s.loadDeviceParts(ctx, deviceHeartbeatSnapshotParts)
}

// The auth-only path checks the current credential and coverage generations.
// Binding validation and runtime mutation still read all their own parts.
func (s *DynamoDBAIAgentClientSnapshot) loadDeviceParts(ctx context.Context, parts []string) (AIAgentClientSnapshot, bool, error) {
	if err := ctx.Err(); err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	select {
	case <-s.done:
		return AIAgentClientSnapshot{}, false, errDynamoDBAIAgentClientSnapshotClosed()
	default:
	}
	// Reuse the cancellable AWS credential cache, independently of snapshot writes.
	credentials, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	ctx = context.WithValue(ctx, deviceHeartbeatSnapshotContextKey{}, true)
	ctx = context.WithValue(ctx, aiAgentReadPartsContextKey{}, parts)
	items, err := s.readMembershipCommit(ctx, nil, credentials)
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if len(current) == 0 {
		return AIAgentClientSnapshot{}, false, nil
	}
	if dynamoDBAIAgentClientSnapshotItemIsLegacy(current) {
		snapshot, _, err := decodeLegacyDynamoDBAIAgentClientSnapshot(current)
		return snapshot, err == nil, err
	}
	snapshot, err := s.runtimeIndex.decodeDeviceParts(current, items, parts)
	return snapshot, err == nil, err
}

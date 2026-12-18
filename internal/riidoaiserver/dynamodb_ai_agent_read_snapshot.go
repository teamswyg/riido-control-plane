package riidoaiserver

import "context"

// Reads must not change the command actor's part hashes or save baselines.
// A private loader reuses the same atomic commit/chunk/hash validation.
func (s *DynamoDBAIAgentClientSnapshot) loadReadOnlySnapshot(ctx context.Context) (AIAgentClientSnapshot, bool, error) {
	if err := ctx.Err(); err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	select {
	case <-s.done:
		return AIAgentClientSnapshot{}, false, errDynamoDBAIAgentClientSnapshotClosed()
	default:
	}
	credentials, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	loader := &DynamoDBAIAgentClientSnapshot{
		region: s.region, tableName: s.tableName, endpoint: s.endpoint,
		endpointHost: s.endpointHost, httpClient: s.httpClient, now: s.now,
		metrics: s.metrics,
	}
	return loader.load(context.WithValue(ctx, taskAgentFreshSnapshotContextKey{}, true), credentials)
}

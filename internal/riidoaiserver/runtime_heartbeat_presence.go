package riidoaiserver

import "context"

// Only timestamps for an already registered process can bypass the writer.
// Run normal validation on a private view. New processes, commands, profile
// pruning, changed provider data and scheduled saves stay on the writer.
func (s *PersistentAIAgentClientStore) refreshUnchangedRuntime(ctx context.Context, principal AuthorizationResult, req DeviceRuntimeSnapshotSyncRequest) (DeviceRuntimeSnapshotSyncResponse, *agentRuntimePresence, error) {
	var empty DeviceRuntimeSnapshotSyncResponse
	native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	if !ok || native == nil || s.shouldSaveHeartbeatSnapshot() || req.StartedAt.IsZero() || req.PID == 0 {
		return empty, nil, nil
	}
	view, err := committedDeviceView(ctx, native)
	if err != nil {
		return empty, nil, err
	}
	if principal.credentialGeneration != "" && principal.credentialGeneration != view.deviceCredentials[req.DeviceID].credentialGeneration {
		return empty, nil, ErrAuthorizationForbidden
	}
	s.mu.Lock()
	view.daemonClientPolicy = s.daemonClientPolicy
	view.expectedDaemonProfile = s.expectedDaemonProfile
	s.mu.Unlock()
	key := daemonStorageKeyFor(req.DeviceID, req.Profile, req.DaemonID)
	daemon, found := view.daemons[key]
	if !found || daemon.Availability != DaemonAvailabilityOnline || daemon.PID != req.PID || !daemon.StartedAt.Equal(req.StartedAt) || daemon.DaemonID != req.DaemonID {
		return empty, nil, nil
	}
	before, ok := view.runtimePresenceLocked(daemon)
	if !ok {
		return empty, nil, nil
	}
	response, changed, err := view.syncAIAgentDaemonRuntimeSnapshot(ctx, principal, req)
	if changed || err != nil {
		return empty, nil, nil
	}
	record, ok := view.runtimePresenceLocked(response.Daemon)
	if !ok || record.Fingerprint != before.Fingerprint || record.Key != before.Key {
		return empty, nil, nil
	}
	// A concurrent writer can install a different owner, process or binding.
	// Never copy the private view back into the shared store.
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, found := s.daemons[key]; found && current.Availability == DaemonAvailabilityOnline {
		if identity, valid := s.runtimePresenceLocked(current); valid && identity.Fingerprint == record.Fingerprint && identity.Key == record.Key {
			s.applyRuntimePresenceLocked(key, current, record)
		}
	}
	return response, &record, nil
}

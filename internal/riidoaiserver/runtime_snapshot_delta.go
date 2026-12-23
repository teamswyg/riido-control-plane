package riidoaiserver

import (
	"context"
	"errors"
	"strings"
)

// Called under operationMu. Runtime updates own devices, daemons and their
// replay events. Never rebuild conversation or membership parts on this path.
func (s *PersistentAIAgentClientStore) syncRuntimeDelta(ctx context.Context, native *DynamoDBAIAgentClientSnapshot, principal AuthorizationResult, req DeviceRuntimeSnapshotSyncRequest) (DeviceRuntimeSnapshotSyncResponse, *agentRuntimePresence, bool, error) {
	var empty DeviceRuntimeSnapshotSyncResponse
	select {
	case <-native.done:
		return empty, nil, true, errDynamoDBAIAgentClientSnapshotClosed()
	default:
	}
	creds, err := native.desktopPresenceCredentials(ctx)
	if err != nil {
		return empty, nil, true, err
	}
	parts := []string{dynamoDBAIAgentClientSnapshotPartDevices, dynamoDBAIAgentClientSnapshotPartDeviceCredentials, dynamoDBAIAgentClientSnapshotPartDaemons, dynamoDBAIAgentClientSnapshotPartEvents}
	for range 3 {
		delta, err := native.readDeviceParts(ctx, creds, parts)
		if err != nil {
			return empty, nil, true, err
		}
		if delta == nil {
			return empty, nil, false, nil
		}
		if s.version != delta.snapshot.Version {
			s.requireConnectionReload()
		}
		view := NewDevelopmentAIAgentClientStore()
		if err := view.restoreSnapshot(delta.snapshot); err != nil {
			return empty, nil, true, err
		}
		credential := view.deviceCredentials[strings.TrimSpace(req.DeviceID)]
		if principal.credentialGeneration != "" && principal.credentialGeneration != credential.credentialGeneration {
			return empty, nil, true, ErrAuthorizationForbidden
		}
		s.mu.Lock()
		view.expectedDaemonProfile = s.expectedDaemonProfile
		view.daemonClientPolicy = s.daemonClientPolicy
		s.preserveRuntimeSnapshotLivenessLocked(view.devices, view.daemons, view.deviceCredentials)
		s.mu.Unlock()
		view.stagedClientEvents = &stagedClientEvents{}
		response, changed, syncErr := view.syncAIAgentDaemonRuntimeSnapshot(ctx, principal, req)
		if syncErr != nil && !changed {
			return response, nil, true, syncErr
		}
		save := changed || s.shouldSaveHeartbeatSnapshot()
		if save {
			state, err := view.snapshot(s.snapshotNow().UTC())
			if err != nil {
				return empty, nil, true, err
			}
			changes := map[string]any{dynamoDBAIAgentClientSnapshotPartDevices: state.Devices, dynamoDBAIAgentClientSnapshotPartDaemons: state.Daemons}
			if len(view.stagedClientEvents.events) > 0 {
				changes[dynamoDBAIAgentClientSnapshotPartEvents] = state.Events
			}
			err = native.writeDeviceParts(ctx, creds, delta, changes)
			if errors.Is(err, errAIAgentSnapshotConflict) {
				continue
			}
			if err != nil {
				s.requireConnectionReload()
				return empty, nil, true, err
			}
			s.snapshotReloadMu.Lock()
			s.snapshotLastSavedAt = delta.snapshot.SavedAt
			s.snapshotReloadMu.Unlock()
		}
		presence, ok := view.runtimePresenceLocked(response.Daemon)
		s.mu.Lock()
		if save && s.version == delta.snapshot.Version {
			s.version++
		}
		s.devices, s.daemons, s.events = view.devices, view.daemons, view.events
		for _, event := range view.stagedClientEvents.events {
			s.fanoutClientEventLocked(event)
		}
		s.mu.Unlock()
		if !ok || syncErr != nil {
			return response, nil, true, syncErr
		}
		return response, &presence, true, nil
	}
	s.requireConnectionReload()
	return empty, nil, true, errAIAgentSnapshotConflict
}

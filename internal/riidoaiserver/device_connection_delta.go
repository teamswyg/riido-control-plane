package riidoaiserver

import (
	"context"
	"errors"
)

// The caller holds operationMu. Only an empty or inline legacy store needs
// the original full-save path. Never fall back on a failed read or conflict.
func (s *PersistentAIAgentClientStore) connectDeviceDelta(ctx context.Context, principal AuthorizationResult, connect func(*DevelopmentAIAgentClientStore) (DeviceRecord, error)) (DeviceRecord, bool, error) {
	native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	if !ok || native == nil {
		return DeviceRecord{}, false, nil
	}
	select {
	case <-native.done:
		return DeviceRecord{}, true, errDynamoDBAIAgentClientSnapshotClosed()
	default:
	}
	creds, err := native.desktopPresenceCredentials(ctx)
	if err != nil {
		return DeviceRecord{}, true, err
	}
	for range 3 {
		if err := ctx.Err(); err != nil {
			return DeviceRecord{}, true, err
		}
		delta, err := native.readDeviceConnection(ctx, creds)
		if err != nil {
			return DeviceRecord{}, true, err
		}
		if delta == nil {
			return DeviceRecord{}, false, nil
		}
		if delta.snapshot.Version != s.version {
			s.requireConnectionReload()
		}
		// Verify against the committed credential on every attempt, including
		// retries after a concurrent enrollment or workspace connection.
		view := NewDevelopmentAIAgentClientStore()
		if err := view.restoreSnapshot(delta.snapshot); err != nil {
			return DeviceRecord{}, true, err
		}
		device, err := connect(view)
		if err != nil {
			return DeviceRecord{}, true, err
		}
		delta.snapshot.DeviceConnectionGrants = copyDeviceConnectionGrants(view.deviceConnectionGrants)
		delta.addWorkspace(device, principal.WorkspaceID)
		if err := native.writeDeviceConnection(ctx, creds, delta); errors.Is(err, errAIAgentSnapshotConflict) {
			continue
		} else if err != nil {
			s.requireConnectionReload()
			return DeviceRecord{}, true, err
		}
		key := deviceConnectionGrantKey(device.DeviceID, principal.PrincipalID, principal.WorkspaceID)
		s.publishDeviceConnection(device, view.deviceConnectionGrants[device.DeviceID][key], delta.snapshot.Version)
		return device, true, nil
	}
	s.requireConnectionReload()
	return DeviceRecord{}, true, errAIAgentSnapshotConflict
}

// The delta cannot make an out-of-date writer current, or establish the
// outcome of an interrupted transaction. Fence unrelated local saves.
func (s *PersistentAIAgentClientStore) requireConnectionReload() {
	s.snapshotReloadMu.Lock()
	s.snapshotReloadRequired = true
	s.snapshotReloadMu.Unlock()
}

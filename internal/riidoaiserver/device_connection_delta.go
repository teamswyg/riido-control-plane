package riidoaiserver

import (
	"context"
	"errors"
	"strings"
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
			return DeviceRecord{}, true, err
		}
		key := deviceConnectionGrantKey(device.DeviceID, principal.PrincipalID, principal.WorkspaceID)
		s.publishDeviceConnection(device, view.deviceConnectionGrants[device.DeviceID][key], delta.snapshot.Version)
		return device, true, nil
	}
	return DeviceRecord{}, true, errAIAgentSnapshotConflict
}

// Publish only the confirmed connection. Never replace newer runtime
// observations, rotate credentials or mark unrelated snapshots as fresh.
func (s *PersistentAIAgentClientStore) publishDeviceConnection(device DeviceRecord, grant DeviceConnectionGrant, version int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := device.DeviceID
	if s.deviceConnectionGrants == nil {
		s.deviceConnectionGrants = map[string]map[string]DeviceConnectionGrant{}
	}
	if s.deviceConnectionGrants[id] == nil {
		s.deviceConnectionGrants[id] = map[string]DeviceConnectionGrant{}
	}
	key := deviceConnectionGrantKey(id, grant.PrincipalID, grant.WorkspaceID)
	s.deviceConnectionGrants[id][key] = grant
	if s.version == version {
		s.version++
	}
	for i := range s.devices {
		if s.devices[i].DeviceID == id {
			s.devices[i].ConnectedWorkspaceIDs = addConnectedWorkspace(s.devices[i].ConnectedWorkspaceIDs, strings.TrimSpace(grant.WorkspaceID))
			return
		}
	}
	s.devices = append(s.devices, copyDevice(device))
}

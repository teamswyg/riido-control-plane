package riidoaiserver

import "strings"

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

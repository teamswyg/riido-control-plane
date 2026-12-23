package riidoaiserver

import (
	"context"
)

type deviceConnectionDelta struct {
	current        map[string]map[string]string
	snapshot       AIAgentClientSnapshot
	devicesChanged bool
}

func (d *deviceConnectionDelta) addWorkspace(device DeviceRecord, workspace string) {
	for i := range d.snapshot.Devices {
		stored := &d.snapshot.Devices[i]
		if stored.DeviceID != device.DeviceID {
			continue
		}
		if !deviceConnectedToWorkspace(*stored, workspace) {
			stored.ConnectedWorkspaceIDs = addConnectedWorkspace(stored.ConnectedWorkspaceIDs, workspace)
			d.devicesChanged = true
		}
		return
	}
	d.snapshot.Devices = append(d.snapshot.Devices, device)
	d.devicesChanged = true
}

func (s *DynamoDBAIAgentClientSnapshot) readDeviceConnection(ctx context.Context, creds AWSCredentials) (*deviceConnectionDelta, error) {
	parts := []string{dynamoDBAIAgentClientSnapshotPartDeviceCredentials, dynamoDBAIAgentClientSnapshotPartDevices, dynamoDBAIAgentClientSnapshotPartDeviceConnections}
	return s.readDeviceParts(ctx, creds, parts)
}

func (s *DynamoDBAIAgentClientSnapshot) readDeviceParts(ctx context.Context, creds AWSCredentials, parts []string) (*deviceConnectionDelta, error) {
	ctx = context.WithValue(ctx, aiAgentReadPartsContextKey{}, parts)
	items, err := s.readMembershipCommit(ctx, nil, creds)
	if err != nil {
		return nil, err
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if current == nil || dynamoDBAIAgentClientSnapshotItemIsLegacy(current) {
		return nil, nil
	}
	var hashes map[string]string
	if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
		return nil, err
	}
	for _, name := range parts {
		if name != dynamoDBAIAgentClientSnapshotPartDeviceConnections && hashes[name] == "" {
			return nil, errAIAgentSnapshotConflict
		}
	}
	snapshot, _, err := decodeAgentReadProjection(ctx, items, parts, nil)
	if err != nil {
		return nil, err
	}
	return &deviceConnectionDelta{current: current, snapshot: snapshot}, nil
}

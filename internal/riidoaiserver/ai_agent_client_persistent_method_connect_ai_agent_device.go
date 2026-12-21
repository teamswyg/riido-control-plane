package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) ConnectAIAgentDevice(ctx context.Context, principal AuthorizationResult, machineID string) (DeviceRecord, error) {
	if err := s.lockOperationContext(ctx); err != nil {
		return DeviceRecord{}, err
	}
	defer s.operationMu.Unlock()
	if device, handled, err := s.connectDeviceDelta(ctx, principal, func(view *DevelopmentAIAgentClientStore) (DeviceRecord, error) {
		return view.ConnectAIAgentDevice(ctx, principal, machineID)
	}); handled {
		return device, err
	}
	if err := s.reloadSnapshot(ctx); err != nil {
		return DeviceRecord{}, err
	}
	grantsBefore := s.desktopPresenceGrantCheckpoint()
	device, err := s.DevelopmentAIAgentClientStore.ConnectAIAgentDevice(ctx, principal, machineID)
	if err != nil {
		return device, err
	}
	return device, s.commitDesktopPresenceGrants(ctx, grantsBefore)
}

package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) AuthorizeDeviceCredential(ctx context.Context, deviceID, deviceSecret string, req AuthorizationRequest) (AuthorizationResult, error) {
	if req.Resource == AuthorizationResourceAgent && req.Action == AuthorizationActionHeartbeat && req.AgentID != "" {
		if reader, ok := s.snapshotStore.(deviceHeartbeatSnapshotReader); ok {
			return authorizeDeviceHeartbeat(ctx, reader, deviceID, deviceSecret, req)
		}
	}
	// An event needs current credentials and coverage generations, never the
	// mutable writer snapshot. Preserve the event-specific authorization checks.
	binding := req.Action == AuthorizationActionRead && req.DeviceID == deviceID && deviceID != ""
	event := req.Action == AuthorizationActionEventsWrite && req.AgentID != ""
	runtime := req.Action == AuthorizationActionProviderStatusWrite && req.AgentID == "" && req.DeviceID == deviceID && deviceID != ""
	if req.Resource == AuthorizationResourceAgent && (event || runtime || binding) {
		if reader, ok := s.snapshotStore.(deviceHeartbeatSnapshotReader); ok {
			view, err := committedDeviceView(ctx, reader)
			if err != nil {
				return AuthorizationResult{}, err
			}
			return view.AuthorizeDeviceCredential(ctx, deviceID, deviceSecret, req)
		}
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return AuthorizationResult{}, err
	}
	defer s.operationMu.Unlock()
	if err := s.reloadSnapshot(ctx); err != nil {
		return AuthorizationResult{}, err
	}
	return s.DevelopmentAIAgentClientStore.AuthorizeDeviceCredential(ctx, deviceID, deviceSecret, req)
}

func committedDeviceView(ctx context.Context, reader deviceHeartbeatSnapshotReader) (*DevelopmentAIAgentClientStore, error) {
	snapshot, found, err := reader.loadDeviceHeartbeatSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrAuthorizationUnauthenticated
	}
	view := NewDevelopmentAIAgentClientStore()
	if err := view.restoreSnapshot(snapshot); err != nil {
		return nil, err
	}
	return view, nil
}

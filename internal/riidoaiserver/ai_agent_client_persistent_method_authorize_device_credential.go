package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) AuthorizeDeviceCredential(ctx context.Context, deviceID, deviceSecret string, req AuthorizationRequest) (AuthorizationResult, error) {
	if req.Resource == AuthorizationResourceAgent && req.Action == AuthorizationActionHeartbeat && req.AgentID != "" {
		if reader, ok := s.snapshotStore.(deviceHeartbeatSnapshotReader); ok {
			return authorizeDeviceHeartbeat(ctx, reader, deviceID, deviceSecret, req)
		}
	}
	if req.Resource == AuthorizationResourceAgent && req.Action == AuthorizationActionPoll && req.AgentID != "" && deviceID != "" && req.DeviceID == deviceID {
		if native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && native != nil {
			if auth, handled, err := s.authorizeMatchingPoll(ctx, native, deviceID, deviceSecret, req); handled {
				return auth, err
			}
		}
	}
	// An event needs current credentials and coverage generations, never the
	// mutable writer snapshot. Preserve the event-specific authorization checks.
	binding := req.Action == AuthorizationActionRead && req.DeviceID == deviceID && deviceID != ""
	event := req.Action == AuthorizationActionEventsWrite && req.AgentID != ""
	runtime := req.Action == AuthorizationActionProviderStatusWrite && req.AgentID == "" && req.DeviceID == deviceID && deviceID != ""
	if req.Resource == AuthorizationResourceAgent && (event || runtime || binding) {
		if reader, ok := s.snapshotStore.(deviceHeartbeatSnapshotReader); ok {
			var view *DevelopmentAIAgentClientStore
			var err error
			if native, ok := reader.(*DynamoDBAIAgentClientSnapshot); ok {
				view, err = restoreDeviceView(native.loadDeviceParts(ctx, []string{dynamoDBAIAgentClientSnapshotPartDeviceCredentials}))
			} else {
				view, err = committedDeviceView(ctx, reader)
			}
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
	return restoreDeviceView(reader.loadDeviceHeartbeatSnapshot(ctx))
}

func restoreDeviceView(snapshot AIAgentClientSnapshot, found bool, err error) (*DevelopmentAIAgentClientStore, error) {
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

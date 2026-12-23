package riidoaiserver

import (
	"context"
	"reflect"
)

// The poll store separately validates the daemon, device and runtime against
// its registry. Skip the full writer reload only for an identical live binding.
// Changed, deleted and unknown bindings retain the registry recovery path.
func (s *PersistentAIAgentClientStore) authorizeMatchingPoll(ctx context.Context, native *DynamoDBAIAgentClientSnapshot, id, secret string, req AuthorizationRequest) (AuthorizationResult, bool, error) {
	view, err := committedDeviceView(ctx, native)
	if err != nil {
		return AuthorizationResult{}, true, err
	}
	auth, err := view.AuthorizeDeviceCredential(ctx, id, secret, req)
	if err != nil {
		return AuthorizationResult{}, true, err
	}
	committed, found := view.LookupDaemonBinding(req.AgentID)
	if !found || committed.DeviceID != id {
		return AuthorizationResult{}, false, nil
	}
	registered, ok := s.LookupDaemonBinding(req.AgentID)
	return auth, ok && reflect.DeepEqual(committed, registered), ctx.Err()
}

// Each stream refresh must reauthenticate. When both interfaces are backed by
// one native store, validate the secret and bindings on the same committed view.
func (s Server) authenticatedDaemonBindings(ctx context.Context, id, secret string) (AgentRuntimeBindingListResponse, error) {
	req := AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionRead, DeviceID: id}
	if store, ok := s.devices.(*PersistentAIAgentClientStore); ok && store != nil && s.daemonRuntime == store {
		if native, ok := store.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && native != nil {
			parts := agentReadParts(agentReadRuntime)
			view, err := restoreDeviceView(native.loadDeviceParts(ctx, parts))
			if err != nil {
				return AgentRuntimeBindingListResponse{}, err
			}
			principal, err := view.AuthorizeDeviceCredential(ctx, id, secret, req)
			if err != nil {
				return AgentRuntimeBindingListResponse{}, err
			}
			native.mergeSelectedPresence(ctx, view, principal, store.snapshotNow().UTC(), id)
			store.mu.Lock()
			store.preserveRuntimeSnapshotLivenessLocked(view.devices, view.daemons, view.deviceCredentials)
			store.mu.Unlock()
			return view.ListAIAgentDaemonAgentBindings(ctx, principal, id)
		}
	}
	principal, err := s.devices.AuthorizeDeviceCredential(ctx, id, secret, req)
	if err != nil {
		return AgentRuntimeBindingListResponse{}, err
	}
	return s.daemonRuntime.ListAIAgentDaemonAgentBindings(ctx, principal, id)
}

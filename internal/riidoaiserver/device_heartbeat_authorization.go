package riidoaiserver

import (
	"context"
	"strings"
)

type deviceHeartbeatSnapshotReader interface {
	loadDeviceHeartbeatSnapshot(context.Context) (AIAgentClientSnapshot, bool, error)
}

type deviceHeartbeatBindingContextKey struct{}

func deviceHeartbeatContext(ctx context.Context, principal AuthorizationResult) context.Context {
	if principal.heartbeatBinding == nil {
		return ctx
	}
	return context.WithValue(ctx, deviceHeartbeatBindingContextKey{}, *principal.heartbeatBinding)
}

func validateHeartbeatBinding(ctx context.Context, registry AgentRegistry, agentID string, req AgentHeartbeatRequest) error {
	if binding, ok := ctx.Value(deviceHeartbeatBindingContextKey{}).(AgentRuntimeBinding); ok {
		// Only this authenticated request owns the committed binding. Publishing it
		// into the shared snapshot could overwrite a concurrent writer's state.
		return validateHeartbeatAuthorization(AuthorizationResult{heartbeatBinding: &binding}, agentID, req)
	}
	return validateDaemonBinding(registry, agentID, PollRequest{
		DaemonID: req.DaemonID, DeviceID: req.DeviceID, RuntimeID: req.RuntimeID,
	})
}

func authorizeDeviceHeartbeat(ctx context.Context, reader deviceHeartbeatSnapshotReader, deviceID, secret string, req AuthorizationRequest) (AuthorizationResult, error) {
	deviceID = strings.TrimSpace(deviceID)
	snapshot, found, err := reader.loadDeviceHeartbeatSnapshot(ctx)
	if err != nil {
		return AuthorizationResult{}, err
	}
	if !found {
		return AuthorizationResult{}, ErrAuthorizationUnauthenticated
	}
	view := NewDevelopmentAIAgentClientStore()
	if err := view.restoreSnapshot(snapshot); err != nil {
		return AuthorizationResult{}, err
	}
	principal, err := view.AuthorizeDeviceCredential(ctx, deviceID, secret, req)
	if err != nil {
		return AuthorizationResult{}, err
	}
	binding, ok := view.LookupDaemonBinding(req.AgentID)
	if !ok || binding.DeviceID != deviceID {
		return AuthorizationResult{}, ErrAuthorizationForbidden
	}
	principal.heartbeatBinding = &binding
	return principal, nil
}

func validateHeartbeatAuthorization(principal AuthorizationResult, agentID string, req AgentHeartbeatRequest) error {
	if principal.heartbeatBinding == nil {
		return nil
	}
	registry, err := NewStaticAgentRegistry([]AgentRuntimeBinding{*principal.heartbeatBinding})
	if err != nil {
		return err
	}
	return validateDaemonBinding(registry, agentID, PollRequest{
		DaemonID: req.DaemonID, DeviceID: req.DeviceID, RuntimeID: req.RuntimeID,
	})
}

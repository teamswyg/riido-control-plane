package riidoaiserver

import "errors"

var errNativeSessionUnavailable = errors.New("native session unavailable; start a new conversation explicitly")

// A terminal session can be incompatible even when no other thread is active.
var (
	errNativeSessionConfigurationMismatch = errors.New("native session configuration does not match the requested agent, provider, model or worktree")
	errNativeSessionRuntimeMismatch       = errors.New("native session runtime binding is inconsistent")
)

func isNativeSessionConflict(err error) bool {
	return errors.Is(err, errExternalSessionBusy) || errors.Is(err, errNativeSessionUnavailable) || errors.Is(err, errNativeSessionConfigurationMismatch) || errors.Is(err, errNativeSessionRuntimeMismatch)
}

func (s Server) validateFollowupRuntimeBinding(thread AIAgentTaskThreadRecord, req AssignRequest, agentOwnerPrincipalID string) error {
	binding, runtime, err := s.resolveAgentRuntimeFact(req.AgentID)
	if err != nil {
		return assignmentDependencyFailure(err)
	}
	if binding.AgentID != req.AgentID || binding.RuntimeProvider != req.RuntimeProvider || runtimeProviderForAIAgentRuntime(runtime.Kind) != req.RuntimeProvider || binding.DeviceID == "" || binding.DaemonID == "" || binding.RuntimeID == "" || runtime.RuntimeID != binding.RuntimeID || runtime.DeviceID != binding.DeviceID || (runtime.DaemonID != "" && runtime.DaemonID != binding.DaemonID) || runtime.OwnerPrincipalID == "" {
		return errNativeSessionRuntimeMismatch
	}
	// A connected account can own an Agent on another account's physical runtime.
	// Revalidate immutable Agent ownership against the authorized current profile.
	if snapshot := thread.AgentSnapshot; snapshot != nil && snapshot.OwnerPrincipalID != "" && snapshot.OwnerPrincipalID != agentOwnerPrincipalID {
		return ErrAuthorizationForbidden
	}
	return nil
}

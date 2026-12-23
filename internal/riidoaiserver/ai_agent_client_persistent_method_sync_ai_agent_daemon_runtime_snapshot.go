package riidoaiserver

import (
	"context"
	"log/slog"
)

func (s *PersistentAIAgentClientStore) SyncAIAgentDaemonRuntimeSnapshot(ctx context.Context, principal AuthorizationResult, req DeviceRuntimeSnapshotSyncRequest) (DeviceRuntimeSnapshotSyncResponse, error) {
	response, presence, err := s.syncRuntimeSnapshotAndCapturePresence(ctx, principal, req)
	if err != nil {
		return response, err
	}
	if native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && native != nil && presence != nil {
		if err := native.saveRuntimePresence(ctx, *presence); err != nil {
			slog.WarnContext(ctx, "ai_agent_runtime_presence_write_failed")
		}
	}
	return response, nil
}

func (s *PersistentAIAgentClientStore) syncRuntimeSnapshotAndCapturePresence(ctx context.Context, principal AuthorizationResult, req DeviceRuntimeSnapshotSyncRequest) (DeviceRuntimeSnapshotSyncResponse, *agentRuntimePresence, error) {
	if response, presence, err := s.refreshUnchangedRuntime(ctx, principal, req); presence != nil || err != nil {
		return response, presence, err
	}
	if err := s.lockOperationContext(ctx); err != nil {
		return DeviceRuntimeSnapshotSyncResponse{}, nil, err
	}
	defer s.operationMu.Unlock()
	if native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && native != nil {
		if response, presence, handled, err := s.syncRuntimeDelta(ctx, native, principal, req); handled {
			return response, presence, err
		}
	}
	if err := s.reloadSnapshot(ctx); err != nil {
		return DeviceRuntimeSnapshotSyncResponse{}, nil, err
	}
	response, changed, err := s.syncAIAgentDaemonRuntimeSnapshot(ctx, principal, req)
	if err != nil {
		if changed {
			if saveErr := s.saveSnapshot(ctx); saveErr != nil {
				return response, nil, saveErr
			}
		}
		return response, nil, err
	}
	if changed || s.shouldSaveHeartbeatSnapshot() {
		if err := s.saveSnapshot(ctx); err != nil {
			return response, nil, err
		}
	}
	s.mu.Lock()
	presence, ok := s.runtimePresenceLocked(response.Daemon)
	s.mu.Unlock()
	if !ok {
		return response, nil, nil
	}
	return response, &presence, nil
}

package riidoaiserver

import (
	"context"
	"encoding/json"
	"sort"
	"time"
)

func (s *DevelopmentAIAgentClientStore) snapshotSyncCursors(ctx context.Context, principal AuthorizationResult) (agentSnapshotSyncCursors, error) {
	return s.syncCursors(ctx, principal, "")
}

func (s *DevelopmentAIAgentClientStore) syncCursors(ctx context.Context, principal AuthorizationResult, threadCursor string) (agentSnapshotSyncCursors, error) {
	bootstrap, err := s.BootstrapAIAgentClient(ctx, principal, ClientKindWeb)
	if err != nil {
		return agentSnapshotSyncCursors{}, err
	}
	normalizeSnapshotSyncBootstrap(&bootstrap)
	profiles, err := s.ListWorkspaceAssignedAgentProfiles(ctx, principal)
	if err != nil {
		return agentSnapshotSyncCursors{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if threadCursor == "" {
		threadCursor = s.threadCursorLocked(principal)
	}
	daemons := map[string]DeviceDaemonRecord{}
	// Scope daemon cursor to visible devices; never hash hidden device state.
	for _, device := range bootstrap.Devices {
		for key, daemon := range s.daemons {
			if daemon.DeviceID != device.DeviceID {
				continue
			}
			daemon.LastSeenAt, daemon.UptimeSeconds = time.Time{}, 0
			daemons[key] = daemon
		}
	}
	return agentSnapshotSyncCursors{
		Threads: threadCursor, Membership: snapshotSyncHash(profiles),
		Bootstrap: snapshotSyncHash(bootstrap), Presence: snapshotSyncHash([]any{bootstrap.Devices, daemons}),
	}, nil
}

func snapshotSyncHash(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	} // All inputs are owned JSON records, no arbitrary values.
	return sha256Hex(data)
}

func (s *DevelopmentAIAgentClientStore) threadCursorLocked(principal AuthorizationResult) string {
	taskIDs := make([]string, 0, len(s.taskThreads))
	for id := range s.taskThreads {
		taskIDs = append(taskIDs, id)
	}
	sort.Strings(taskIDs)
	threads := []AIAgentTaskThreadRecord{}
	messages := map[string][]AIAgentTaskThreadHistoryMessage{}
	for _, id := range taskIDs {
		for _, thread := range s.taskThreads[id] {
			if !s.taskThreadVisibleTo(principal, thread) {
				continue
			}
			thread.Lines = nil // Progress is streamed; it does not trigger history GETs.
			threads = append(threads, thread)
			for _, message := range s.taskThreadMessages[thread.ThreadID] {
				if message.Role != "progress" {
					messages[thread.ThreadID] = append(messages[thread.ThreadID], message)
				}
			}
		}
	}
	return snapshotSyncHash([]any{threads, messages})
}

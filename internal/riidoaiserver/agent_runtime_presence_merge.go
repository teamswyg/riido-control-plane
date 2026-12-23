package riidoaiserver

import (
	"context"
	"time"
)

func (s *DynamoDBAIAgentClientSnapshot) mergeRuntimePresence(ctx context.Context, view *DevelopmentAIAgentClientStore, principal AuthorizationResult, now time.Time) bool {
	view.mu.Lock()
	visible := map[string]bool{}
	for _, device := range view.visibleRuntimeDevicesLocked(principal, now) {
		visible[device.DeviceID] = true
	}
	expected := map[string]agentRuntimePresence{}
	var keys []string
	reliable := true
	for key, daemon := range view.daemons {
		if !visible[daemon.DeviceID] || daemon.Availability != DaemonAvailabilityOnline {
			continue
		}
		if record, ok := view.runtimePresenceLocked(daemon); ok {
			expected[key] = record
			keys = append(keys, record.Key)
		} else {
			reliable = false
		}
	}
	view.mu.Unlock()
	records := s.loadRuntimePresences(ctx, keys)
	view.mu.Lock()
	defer view.mu.Unlock()
	for key, identity := range expected {
		record, found := records[identity.Key]
		if !found || record.Fingerprint != identity.Fingerprint || record.ObservedAt.IsZero() || now.Sub(record.ObservedAt) > runtimePresenceFreshness || record.ObservedAt.After(now.Add(5*time.Second)) {
			reliable = false
			continue
		}
		daemon, found := view.daemons[key]
		if !found || daemon.Availability != DaemonAvailabilityOnline {
			reliable = false
			continue
		}
		current, ok := view.runtimePresenceLocked(daemon)
		if !ok || current.Key != record.Key || current.Fingerprint != record.Fingerprint {
			reliable = false
			continue
		}
		view.applyRuntimePresenceLocked(key, daemon, record)
	}
	return reliable
}

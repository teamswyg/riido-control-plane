package riidoaiserver

import (
	"context"
	"time"
)

func (s *DynamoDBAIAgentClientSnapshot) mergeRuntimePresence(ctx context.Context, view *DevelopmentAIAgentClientStore, principal AuthorizationResult, now time.Time) bool {
	view.mu.Lock()
	visible := map[string]bool{}
	for _, device := range view.visibleDevicesLocked(principal) {
		visible[device.DeviceID] = true
	}
	expected := []agentRuntimePresence{}
	var keys []string
	reliable := true
	for _, daemon := range view.daemons {
		if !visible[daemon.DeviceID] || daemon.Availability != DaemonAvailabilityOnline {
			continue
		}
		if record, ok := view.runtimePresenceLocked(daemon); ok {
			expected = append(expected, record)
			keys = append(keys, record.Key)
		} else {
			reliable = false
		}
	}
	view.mu.Unlock()
	records := s.loadRuntimePresences(ctx, keys)
	for _, identity := range expected {
		record, found := records[identity.Key]
		if !found || record.Fingerprint != identity.Fingerprint || record.ObservedAt.IsZero() || now.Sub(record.ObservedAt) > runtimePresenceFreshness || record.ObservedAt.After(now.Add(5*time.Second)) {
			reliable = false
			continue
		}
		view.mu.Lock()
		view.applyRuntimePresenceLocked(record)
		view.mu.Unlock()
	}
	return reliable
}

func (s *DevelopmentAIAgentClientStore) applyRuntimePresenceLocked(record agentRuntimePresence) {
	for key, daemon := range s.daemons {
		expected, ok := s.runtimePresenceLocked(daemon)
		if !ok || expected.Key != record.Key || expected.Fingerprint != record.Fingerprint {
			continue
		}
		if record.ObservedAt.After(daemon.LastSeenAt) {
			daemon.LastSeenAt, daemon.UptimeSeconds = record.ObservedAt, record.UptimeSeconds
			s.daemons[key] = daemon
		}
		for i := range s.devices {
			device := &s.devices[i]
			if device.DeviceID != daemon.DeviceID {
				continue
			}
			if record.ObservedAt.After(device.DaemonLastSeenAt) {
				device.DaemonLastSeenAt = record.ObservedAt
			}
			for j := range device.Runtimes {
				runtime := &device.Runtimes[j]
				if runtime.DaemonID != daemon.DaemonID || runtime.DaemonProfile != daemon.Profile {
					continue
				}
				observed, ok := record.RuntimeDetectedAt[runtime.RuntimeID]
				if ok && observed.After(runtime.LastDetectedAt) && !observed.After(record.ObservedAt.Add(5*time.Second)) {
					runtime.LastDetectedAt = observed
				}
			}
		}
	}
}

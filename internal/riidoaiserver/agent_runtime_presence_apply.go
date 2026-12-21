package riidoaiserver

import "time"

func (s *DevelopmentAIAgentClientStore) applyRuntimePresenceLocked(key string, daemon DeviceDaemonRecord, record agentRuntimePresence) {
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

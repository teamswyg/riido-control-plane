package riidoaiserver

import (
	"encoding/hex"
	"encoding/json"
	"sort"
	"strconv"
	"time"
)

const (
	runtimePresencePKPrefix   = "AI_AGENT_RUNTIME_PRESENCE#"
	runtimePresenceFreshness  = 30 * time.Second
	runtimePresenceWriteFence = "attribute_not_exists(observed_at_ns) OR observed_at_ns <= :observed"
)

type agentRuntimePresence struct {
	Key               string               `json:"-"`
	Session           string               `json:"session,omitempty"`
	Fingerprint       string               `json:"fingerprint"`
	ObservedAt        time.Time            `json:"observed_at"`
	UptimeSeconds     int                  `json:"uptime_seconds"`
	RuntimeDetectedAt map[string]time.Time `json:"runtime_detected_at"`
}

// Identity is an observation fence, never new permission or registration authority.
func (s *DevelopmentAIAgentClientStore) runtimePresenceLocked(daemon DeviceDaemonRecord) (agentRuntimePresence, bool) {
	credential, ok := s.deviceCredentials[daemon.DeviceID]
	device, found := s.deviceByIDLocked(daemon.DeviceID)
	if !ok || !found || daemon.DaemonID == "" || daemon.StartedAt.IsZero() {
		return agentRuntimePresence{}, false
	}
	stable := []string{daemon.DeviceID, daemon.DaemonID, daemon.Profile}
	key, err := json.Marshal(stable)
	if err != nil {
		return agentRuntimePresence{}, false
	}
	identity := append([]string{}, stable...)
	identity = append(identity, hex.EncodeToString(credential.secretHash[:]), credential.ownerPrincipalID, credential.workspaceID, credential.machineID, device.OwnerPrincipalID, daemon.OwnerPrincipalID, daemon.StartedAt.UTC().Format(time.RFC3339Nano), strconv.Itoa(daemon.PID))
	bindings := []string{}
	observed := map[string]time.Time{}
	for _, runtime := range device.Runtimes {
		if runtime.DaemonID != daemon.DaemonID || runtime.DaemonProfile != daemon.Profile {
			continue
		}
		binding, err := json.Marshal([]string{runtime.RuntimeID, runtime.OwnerPrincipalID})
		if err != nil {
			return agentRuntimePresence{}, false
		}
		bindings = append(bindings, string(binding))
		observed[runtime.RuntimeID] = runtime.LastDetectedAt
	}
	sort.Strings(bindings)
	identity = append(identity, bindings...)
	encoded, err := json.Marshal(identity)
	if err != nil {
		return agentRuntimePresence{}, false
	}
	process := daemonPresenceRequest{DaemonID: daemon.DaemonID, PID: daemon.PID, StartedAt: daemon.StartedAt, AppVersion: daemon.AppVersion, Profile: daemon.Profile}
	return agentRuntimePresence{Session: process.session(credential.ownerPrincipalID, hex.EncodeToString(credential.secretHash[:])), Key: runtimePresencePKPrefix + sha256Hex(key), Fingerprint: sha256Hex(encoded), ObservedAt: daemon.LastSeenAt, UptimeSeconds: daemon.UptimeSeconds, RuntimeDetectedAt: observed}, true
}

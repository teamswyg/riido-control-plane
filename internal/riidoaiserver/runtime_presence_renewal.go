package riidoaiserver

import (
	"context"
	"encoding/json"
	"time"
)

// A heartbeat can extend a recently accepted observation, never register a
// runtime. The existing fingerprint is still checked against durable bindings
// on read. No client-supplied timestamps are used as evidence of freshness.
type daemonPresenceRequest struct {
	DaemonID   string    `json:"daemon_id"`
	Profile    string    `json:"profile"`
	PID        int       `json:"pid"`
	StartedAt  time.Time `json:"started_at"`
	AppVersion string    `json:"app_version"`
}

func (r daemonPresenceRequest) session(owner, credentialID string) string {
	r.StartedAt = r.StartedAt.UTC()
	b, err := json.Marshal([]any{owner, credentialID, r})
	if err != nil {
		return ""
	}
	return sha256Hex(b)
}

func (s *DynamoDBAIAgentClientSnapshot) renewRuntimePresence(ctx context.Context, id, session string, req daemonPresenceRequest, now time.Time) (bool, error) {
	key, err := json.Marshal([]string{id, req.DaemonID, req.Profile})
	if err != nil {
		return false, err
	}
	pk := runtimePresencePKPrefix + sha256Hex(key)
	creds, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return false, err
	}
	result := map[string]agentRuntimePresence{}
	if err := s.readRuntimePresenceBatch(ctx, creds, []string{pk}, result); err != nil {
		return false, err
	}
	record, ok := result[pk]
	if !ok || record.Session == "" || record.Session != session || record.Fingerprint == "" ||
		now.Sub(record.ObservedAt) > runtimePresenceFreshness || !now.After(record.ObservedAt) {
		return false, nil
	}
	previous := record.ObservedAt
	record.ObservedAt = now
	record.UptimeSeconds += int(now.Sub(previous) / time.Second)
	for runtime := range record.RuntimeDetectedAt {
		record.RuntimeDetectedAt[runtime] = now
	}
	err = s.writeRuntimePresence(ctx, record, previous)
	if projectionConditionFailed(err) {
		return false, nil
	}
	return err == nil, err
}

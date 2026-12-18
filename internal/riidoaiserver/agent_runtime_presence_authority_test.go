package riidoaiserver

import (
	"testing"
	"time"
)

func TestRuntimePresenceRejectsRevocationRotationAndDifferentDaemonSession(t *testing.T) {
	fixture := newRuntimePresenceScenario(t)
	for _, mode := range []string{"fresh", "revoked", "rotated", "new-session", "expired", "offline"} {
		t.Run(mode, func(t *testing.T) {
			view := NewDevelopmentAIAgentClientStore()
			if err := view.restoreSnapshot(fixture.snapshot); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			switch mode {
			case "revoked":
				delete(view.deviceCredentials, fixture.deviceID)
			case "rotated":
				credential := view.deviceCredentials[fixture.deviceID]
				credential.secretHash[0]++
				view.deviceCredentials[fixture.deviceID] = credential
			case "new-session":
				for key, daemon := range view.daemons {
					if daemon.DeviceID == fixture.deviceID {
						daemon.PID++
						view.daemons[key] = daemon
					}
				}
			case "expired":
				now = now.Add(time.Minute)
			case "offline":
				for key, daemon := range view.daemons {
					if daemon.DeviceID == fixture.deviceID {
						daemon.Availability = DaemonAvailabilityOffline
						view.daemons[key] = daemon
					}
				}
			}
			reliable := fixture.native.mergeRuntimePresence(t.Context(), view, fixture.principal, now)
			device, _ := view.deviceByIDLocked(fixture.deviceID)
			if mode == "fresh" {
				if !reliable || time.Since(device.DaemonLastSeenAt) > time.Minute {
					t.Fatal("fresh observation not merged")
				}
			} else if time.Since(device.DaemonLastSeenAt) < time.Minute {
				t.Fatal("presence crossed durable identity/expiry fence")
			}
		})
	}
}

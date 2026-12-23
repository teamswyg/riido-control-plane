package riidoaiserver

import (
	"fmt"
	"testing"
	"time"
)

func BenchmarkDaemonBindingRefresh(b *testing.B) {
	view := NewDevelopmentAIAgentClientStore()
	view.devices = nil
	now := time.Now().UTC()
	for i := range 420 {
		id := fmt.Sprint(i)
		view.devices = append(view.devices, DeviceRecord{DeviceID: id, OwnerPrincipalID: id, Runtimes: []RuntimeRecord{{DeviceID: id, RuntimeID: id, DaemonID: id, Kind: RuntimeKindCodex, Availability: RuntimeAvailabilityOnline}}})
		view.daemons[id] = DeviceDaemonRecord{DeviceID: id, DaemonID: id, OwnerPrincipalID: id, Availability: DaemonAvailabilityOffline}
		view.agents[id] = AgentClientRecord{AgentID: id, RuntimeID: id, OwnerPrincipalID: id}
		view.deviceCredentials[id] = deviceCredentialRecord{deviceID: id, ownerPrincipalID: id}
	}
	store := &DynamoDBAIAgentClientSnapshot{}
	principal := AuthorizationResult{PrincipalID: "419"}
	devices := copyDevices(view.devices)
	b.ReportAllocs()
	for b.Loop() {
		store.mergeRuntimePresence(b.Context(), view, principal, now)
		view.preserveRuntimeSnapshotLivenessLocked(devices, view.daemons, view.deviceCredentials)
		if _, err := view.ListAIAgentDaemonAgentBindings(b.Context(), principal, "419"); err != nil {
			b.Fatal(err)
		}
	}
}

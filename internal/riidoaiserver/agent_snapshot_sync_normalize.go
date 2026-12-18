package riidoaiserver

import "time"

func normalizeSnapshotSyncBootstrap(bootstrap *ClientBootstrapResponse) {
	for i := range bootstrap.Agents {
		bootstrap.Agents[i].UpdatedAt = time.Time{}
	}
	for i := range bootstrap.Devices {
		device := &bootstrap.Devices[i]
		device.DaemonLastSeenAt = time.Time{}
		for j := range device.Runtimes {
			device.Runtimes[j].LastDetectedAt = time.Time{}
			device.Runtimes[j].ProviderVersionObservedAt = time.Time{}
		}
	}
}

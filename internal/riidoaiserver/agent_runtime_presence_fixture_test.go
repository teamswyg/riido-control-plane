package riidoaiserver

import (
	"strconv"
	"testing"
	"time"
)

func runtimePresenceFixtureCondition(p *membershipDynamoAction, previous map[string]map[string]string) bool {
	old, _ := strconv.ParseInt(previous["observed_at_ns"]["N"], 10, 64)
	next, err := strconv.ParseInt(p.ExpressionAttributeValues[":observed"]["N"], 10, 64)
	return err == nil && (previous == nil || old <= next)
}

type runtimePresenceScenario struct {
	writer    *PersistentAIAgentClientStore
	native    *DynamoDBAIAgentClientSnapshot
	shared    *membershipSharedDynamoFixture
	principal AuthorizationResult
	request   DeviceRuntimeSnapshotSyncRequest
	snapshot  AIAgentClientSnapshot
	deviceID  string
}

func newRuntimePresenceScenario(t *testing.T) *runtimePresenceScenario {
	t.Helper()
	f := newMembershipSharedDynamoFixture(t)
	writer, _ := newMembershipDynamoReplica(t, f)
	principal := AuthorizationResult{PrincipalID: "presence-owner", WorkspaceID: "presence-workspace"}
	enrolled, err := writer.EnrollDeviceCredential(t.Context(), principal, principal.WorkspaceID, EnrollDeviceRequest{DisplayName: "presence fixture", MachineID: "presence-machine"})
	if err != nil {
		t.Fatal(err)
	}
	request := DeviceRuntimeSnapshotSyncRequest{DeviceID: enrolled.DeviceID, DaemonID: enrolled.DeviceID, Profile: "production", PID: 3, StartedAt: time.Now().Add(-time.Hour), Runtimes: []RuntimeSnapshotRecord{{RuntimeID: enrolled.DeviceID + ":codex", Kind: RuntimeKindCodex, Availability: RuntimeAvailabilityOnline, DetectionState: RuntimeDetectionStateDetected}}}
	if _, err := writer.SyncAIAgentDaemonRuntimeSnapshot(t.Context(), principal, request); err != nil {
		t.Fatal(err)
	}
	native := writer.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	snapshot, found, err := native.loadReadOnlySnapshot(t.Context())
	if err != nil || !found {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Minute)
	for i := range snapshot.Devices {
		if snapshot.Devices[i].DeviceID != enrolled.DeviceID {
			continue
		}
		snapshot.Devices[i].DaemonLastSeenAt = old
		for j := range snapshot.Devices[i].Runtimes {
			snapshot.Devices[i].Runtimes[j].LastDetectedAt = old
		}
	}
	for i := range snapshot.Daemons {
		if snapshot.Daemons[i].DeviceID == enrolled.DeviceID {
			snapshot.Daemons[i].LastSeenAt = old
		}
	}
	snapshot.ExpectedVersion, snapshot.Version = snapshot.Version, snapshot.Version+1
	other := newSnapshotDynamoDBStore(t, time.Now().UTC(), f.server.URL, nil)
	t.Cleanup(func() { _ = other.Close() })
	if err := other.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	return &runtimePresenceScenario{writer, native, f, principal, request, snapshot, enrolled.DeviceID}
}

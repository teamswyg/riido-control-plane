package riidoaiserver

import (
	"testing"
	"time"
)

func TestRuntimePresenceCrossReplicaWithoutSavingWholeHeartbeatSnapshot(t *testing.T) {
	fixture := newRuntimePresenceScenario(t)
	fixture.request.UptimeSeconds = 600
	if _, err := fixture.writer.SyncAIAgentDaemonRuntimeSnapshot(t.Context(), fixture.principal, fixture.request); err != nil {
		t.Fatal(err)
	}
	committed, ok, err := fixture.native.loadReadOnlySnapshot(t.Context())
	if err != nil || !ok || committed.Version != fixture.snapshot.Version {
		t.Fatalf("unchanged heartbeat rewrote full snapshot: version=%d want=%d err=%v", committed.Version, fixture.snapshot.Version, err)
	}
	reader, _ := newMembershipDynamoReplica(t, fixture.shared)
	response, err := reader.BootstrapAIAgentClient(t.Context(), fixture.principal, ClientKindWeb)
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range response.Devices {
		if device.DeviceID != fixture.deviceID {
			continue
		}
		if len(device.Runtimes) == 0 || device.Runtimes[0].Availability != RuntimeAvailabilityOnline {
			t.Fatal("other replica lost shared heartbeat")
		}
		state := &agentSnapshotSyncState{client: reader, principal: fixture.principal}
		if _, err := state.refresh(t.Context()); err != nil || !state.presenceReliable {
			t.Fatalf("fresh shared presence not acknowledged: %v", err)
		}
		return
	}
	t.Fatal("device missing")
}

func TestRuntimePresenceLateHeartbeatCannotOverwriteNewerObservation(t *testing.T) {
	fixture := newRuntimePresenceScenario(t)
	fixture.writer.mu.Lock()
	var record agentRuntimePresence
	for _, daemon := range fixture.writer.daemons {
		if daemon.DeviceID == fixture.deviceID {
			record, _ = fixture.writer.runtimePresenceLocked(daemon)
		}
	}
	fixture.writer.mu.Unlock()
	record.ObservedAt = time.Now().UTC()
	if err := fixture.native.saveRuntimePresence(t.Context(), record); err != nil {
		t.Fatal(err)
	}
	late := record
	late.ObservedAt = record.ObservedAt.Add(-time.Minute)
	if err := fixture.native.saveRuntimePresence(t.Context(), late); err != nil {
		t.Fatal(err)
	}
	current, ok, err := fixture.native.loadRuntimePresence(t.Context(), record.Key)
	if err != nil || !ok || !current.ObservedAt.Equal(record.ObservedAt) {
		t.Fatalf("late presence replaced newer observation: %v", err)
	}
}

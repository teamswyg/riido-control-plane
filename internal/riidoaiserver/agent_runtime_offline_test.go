package riidoaiserver

import (
	"testing"
)

func TestCrossReplicaAssignmentRejectsOfflineViewDespiteLocalHeartbeat(t *testing.T) {
	f := newReplicaEligibility(t)
	reader, _ := newMembershipDynamoReplica(t, f.shared)
	srv := Server{aiAgent: reader}
	// Keep this replica online while another writer stops the durable daemon.
	list, err := reader.ListAIAgentTaskAssignableAgents(t.Context(), f.principal, "task")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := srv.assignmentRuntime(t.Context(), list, replicaAgentID); err != nil {
		t.Fatal(err)
	}
	stopped, found, err := f.native.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !found {
		t.Fatalf("load before stop: %v", err)
	}
	for i := range stopped.Daemons {
		if stopped.Daemons[i].DeviceID == f.deviceID {
			stopped.Daemons[i].Availability = DaemonAvailabilityOffline
		}
	}
	stopped.ExpectedVersion, stopped.Version = stopped.Version, stopped.Version+1
	if err := f.native.SaveAIAgentClientSnapshot(t.Context(), stopped); err != nil {
		t.Fatal(err)
	}
	if _, online := reader.LookupAgent(replicaAgentID); !online {
		t.Fatal("expected stale positive on reader")
	}
	list, err = reader.ListAIAgentTaskAssignableAgents(t.Context(), f.principal, "task")
	if err != nil {
		t.Fatal(err)
	}
	if containsString(aiAgentIDs(srv.runtimeBoundAssignableAgents(list)), replicaAgentID) {
		t.Fatal("stopped daemon listed")
	}
	if _, _, err := srv.assignmentRuntime(t.Context(), list, replicaAgentID); err == nil {
		t.Fatal("stopped daemon accepted")
	}
}

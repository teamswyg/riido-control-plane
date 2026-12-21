package riidoaiserver

import (
	"testing"
	"time"
)

func TestCrossReplicaAssignmentAfterStaleThreadRecovery(t *testing.T) {
	f := newReplicaEligibility(t)
	reader, _ := newMembershipDynamoReplica(t, f.shared)
	s, found, err := f.native.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !found {
		t.Fatalf("load: %v", err)
	}
	s.TaskThreads = map[string][]AIAgentTaskThreadRecord{"old": {{ThreadID: "old", TaskID: "old", AgentID: replicaAgentID, AssignmentID: "old", AssignmentState: AgentAssignmentStateRunning, StartedAt: time.Now().Add(-48 * time.Hour)}}}
	s.ExpectedVersion, s.Version = s.Version, s.Version+1
	if err := f.native.SaveAIAgentClientSnapshot(t.Context(), s); err != nil {
		t.Fatal(err)
	}
	list, err := reader.ListAIAgentTaskAssignableAgents(t.Context(), f.principal, "task")
	if err != nil {
		t.Fatal(err)
	}
	srv := Server{aiAgent: reader}
	if !containsString(aiAgentIDs(srv.runtimeBoundAssignableAgents(list)), replicaAgentID) {
		t.Fatal("lost current runtime during stale repair")
	}
	if _, _, err := srv.assignmentRuntime(t.Context(), list, replicaAgentID); err != nil {
		t.Fatal(err)
	}
}

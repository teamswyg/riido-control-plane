package riidoaiserver

import (
	"testing"
	"time"
)

// A replica whose cache predates the registration must neither project the
// first runtime event outside the comment nor write back its stale links.
func TestCommentThreadLinkSurvivesStaleReplicaEvent(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	registering, _ := newMembershipDynamoReplica(t, f)
	stale, _ := newMembershipDynamoReplica(t, f)
	if err := stale.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	if _, _, err := registering.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-replica", request); err != nil {
		t.Fatal(err)
	}
	event := TaskEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: "asn-replica", State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"}
	// The fence rejects the stale save; the replica reloads the link and reapplies
	// the event itself, since a heartbeat-generated event is never retried.
	if err := stale.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, event); err != nil {
		t.Fatal(err)
	}
	fresh, _ := newMembershipDynamoReplica(t, f)
	fresh.mu.Lock()
	defer fresh.mu.Unlock()
	thread, ok := fresh.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, "asn-replica")
	if !ok || thread.ConversationID != "comment:root" || thread.SourceCommentID != "reply" {
		t.Fatalf("retried event left the execution outside its comment: %+v", thread)
	}
	if _, kept := fresh.pendingCommentThreadLinks["asn-replica"]; !kept {
		t.Fatalf("stale replica erased the pending link before publication: %+v", fresh.pendingCommentThreadLinks)
	}
}

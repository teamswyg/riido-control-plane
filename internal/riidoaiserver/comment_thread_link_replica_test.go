package riidoaiserver

import (
	"errors"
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
	if err := registering.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-replica", request); err != nil {
		t.Fatal(err)
	}
	event := TaskEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: "asn-replica", State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"}
	err := stale.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, event)
	if !errors.Is(err, errTaskAgentSnapshotChanged) {
		t.Fatalf("stale replica committed over the registration: %v", err)
	}
	// The daemon retries the same event; the replica now reloads the link.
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

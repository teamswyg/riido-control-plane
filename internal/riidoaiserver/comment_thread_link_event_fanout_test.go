package riidoaiserver

import (
	"errors"
	"testing"
	"time"
)

// A stale replica's rejected /events projection must not reach subscribers;
// the daemon's retry of the same event delivers it once.
func TestCommentThreadLinkRejectedEventProjectionIsNotFannedOut(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	registering, _ := newMembershipDynamoReplica(t, f)
	stale, _ := newMembershipDynamoReplica(t, f)
	if err := stale.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	_, events, cancel, err := stale.SubscribeAIAgentClientEvents(t.Context(), AuthorizationResult{PrincipalID: "user-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	evidence, request := commentThreadLinkFixture()
	if err := registering.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-event-fanout", request); err != nil {
		t.Fatal(err)
	}
	event := TaskEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: "asn-event-fanout", State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"}
	if err := stale.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, event); !errors.Is(err, errTaskAgentSnapshotChanged) {
		t.Fatalf("stale projection was not fenced: %v", err)
	}
	if delivered := drainClientEvents(events); delivered != 0 {
		t.Fatalf("rejected projection reached %d subscriber events", delivered)
	}
	if err := stale.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, event); err != nil {
		t.Fatal(err)
	}
	if delivered := drainClientEvents(events); delivered == 0 {
		t.Fatal("committed projection never reached subscribers")
	}
}

func drainClientEvents(events <-chan ClientStreamEvent) int {
	delivered := 0
	for {
		select {
		case <-events:
			delivered++
		case <-time.After(100 * time.Millisecond):
			return delivered
		}
	}
}

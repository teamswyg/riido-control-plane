package riidoaiserver

import (
	"testing"
	"time"
)

// A stale replica's rejected /events projection must not reach subscribers;
// its reapplied attempt delivers the event exactly as a fresh replica would.
func TestCommentThreadLinkRejectedEventProjectionIsNotFannedOut(t *testing.T) {
	fresh := linkedRunningEventDeliveries(t, false)
	if fresh == 0 {
		t.Fatal("committed projection never reached subscribers")
	}
	if stale := linkedRunningEventDeliveries(t, true); stale != fresh {
		t.Fatalf("stale replica delivered %d events, fresh replica %d", stale, fresh)
	}
}

func linkedRunningEventDeliveries(t *testing.T, stale bool) int {
	t.Helper()
	f := newMembershipSharedDynamoFixture(t)
	replica, _ := newMembershipDynamoReplica(t, f)
	if err := replica.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	registering := replica
	if stale {
		registering, _ = newMembershipDynamoReplica(t, f)
	}
	evidence, request := commentThreadLinkFixture()
	if _, _, err := registering.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-event-fanout", request); err != nil {
		t.Fatal(err)
	}
	_, events, cancel, err := replica.SubscribeAIAgentClientEvents(t.Context(), AuthorizationResult{PrincipalID: "user-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	event := TaskEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: "asn-event-fanout", State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"}
	if err := replica.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, event); err != nil {
		t.Fatal(err)
	}
	return drainClientEvents(events)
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

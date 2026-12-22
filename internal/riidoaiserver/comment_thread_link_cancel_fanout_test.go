package riidoaiserver

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// A store's client error rejects a sent write outright; only a lost response
// or a server error leaves its commit uncertain.
func TestSentSnapshotWriteFailureMarksOnlyUncertainOutcomes(t *testing.T) {
	for _, tc := range []struct {
		err     error
		unknown bool
	}{
		{awsJSONAPIError{statusCode: http.StatusBadRequest, body: []byte(`{"__type":"AccessDeniedException"}`)}, false},
		{awsJSONAPIError{statusCode: http.StatusInternalServerError}, true},
		{context.DeadlineExceeded, true},
	} {
		if got := snapshotSaveMayHaveCommitted(markSentSnapshotWriteFailure(tc.err)); got != tc.unknown {
			t.Fatalf("%v: may have committed = %v, want %v", tc.err, got, tc.unknown)
		}
	}
}

// A deadline that cuts the wait short while the save is still reading the
// committed snapshot leaves nothing sent, so the projection stays private.
func TestCommentThreadLinkCancelBeforeWriteIsNotFannedOut(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	replica, _ := newMembershipDynamoReplica(t, f)
	if err := replica.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	if _, _, err := replica.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-cancel", request); err != nil {
		t.Fatal(err)
	}
	_, events, cancelSubscription, err := replica.SubscribeAIAgentClientEvents(t.Context(), AuthorizationResult{PrincipalID: "user-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer cancelSubscription()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	f.mu.Lock()
	f.beforeOwnedSnapshotRead = func() { cancel(); time.Sleep(50 * time.Millisecond) }
	f.mu.Unlock()
	event := TaskEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: "asn-cancel", State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"}
	if err := replica.RecordAIAgentAssignmentEvent(ctx, evidence.AgentID, AgentEventRequest{}, event); err == nil || snapshotSaveMayHaveCommitted(err) {
		t.Fatalf("a save cancelled before its write reported a possible commit: %v", err)
	}
	if delivered := drainClientEvents(events); delivered != 0 {
		t.Fatalf("uncommitted projection reached %d subscriber events", delivered)
	}
}

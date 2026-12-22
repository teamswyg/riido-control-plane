package riidoaiserver

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// A save that fails before its transaction is sent certainly did not commit,
// so its projected events never reach subscribers.
func TestCommentThreadLinkPreCommitSaveFailureIsNotFannedOut(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	replica, _ := newMembershipDynamoReplica(t, f)
	if err := replica.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	if _, _, err := replica.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-precommit", request); err != nil {
		t.Fatal(err)
	}
	_, events, cancel, err := replica.SubscribeAIAgentClientEvents(t.Context(), AuthorizationResult{PrincipalID: "user-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	f.mu.Lock()
	f.beforeOwnedSnapshotRead = func() { panic(http.ErrAbortHandler) }
	f.mu.Unlock()
	event := TaskEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: "asn-precommit", State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"}
	err = replica.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, event)
	if err == nil || snapshotSaveMayHaveCommitted(err) {
		t.Fatalf("owned read failure was not a certain pre-commit failure: %v", err)
	}
	if delivered := drainClientEvents(events); delivered != 0 {
		t.Fatalf("uncommitted projection reached %d subscriber events", delivered)
	}
}

func TestSnapshotCommitUnknownMarksOnlySentWrites(t *testing.T) {
	store := &DynamoDBAIAgentClientSnapshot{done: make(chan struct{})}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if err := store.waitErrorReply(cancelled, make(chan error)); !snapshotSaveMayHaveCommitted(err) {
		t.Fatalf("interrupted wait for an accepted save is not ambiguous: %v", err)
	}
	if snapshotSaveMayHaveCommitted(withFailureStage("owned_save_read", errTaskAgentSnapshotChanged)) {
		t.Fatal("pre-commit failure reported as possibly committed")
	}
}

func TestCommentThreadLinkPreCommitProgressFailureIsNotFannedOut(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	replica, _ := newMembershipDynamoReplica(t, f)
	if err := replica.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	if _, _, err := replica.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-precommit-progress", request); err != nil {
		t.Fatal(err)
	}
	_, events, cancel, err := replica.SubscribeAIAgentClientEvents(t.Context(), AuthorizationResult{PrincipalID: "user-1"})
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	f.mu.Lock()
	f.beforeOwnedSnapshotRead = func() { panic(http.ErrAbortHandler) }
	f.mu.Unlock()
	batch := AgentThreadProgressBatchRequest{AssignmentID: "asn-precommit-progress", TaskID: evidence.TaskID, Lines: []AgentThreadProgressLine{{Seq: 1, Message: "reading"}}}
	if _, err := replica.RecordAIAgentThreadProgress(t.Context(), evidence.AgentID, batch); err == nil || snapshotSaveMayHaveCommitted(err) {
		t.Fatalf("owned read failure was not a certain pre-commit failure: %v", err)
	}
	if delivered := drainClientEvents(events); delivered != 0 {
		t.Fatalf("uncommitted progress reached %d subscriber events", delivered)
	}
}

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

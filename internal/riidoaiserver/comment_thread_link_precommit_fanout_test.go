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
	_, sent := withSnapshotWriteTracking(cancelled)
	if err := store.waitErrorReply(cancelled, make(chan error), sent); snapshotSaveMayHaveCommitted(err) {
		t.Fatalf("a wait cut short before the write was sent reported a possible commit: %v", err)
	}
	sent.Store(true)
	if err := store.waitErrorReply(cancelled, make(chan error), sent); !snapshotSaveMayHaveCommitted(err) {
		t.Fatalf("a wait cut short after the write was sent is not ambiguous: %v", err)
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

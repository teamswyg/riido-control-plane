package riidoaiserver

import (
	"sync/atomic"
	"testing"
	"time"
)

// An update for an execution whose thread already exists never consults the
// pending links, so a link registered elsewhere must not make it discard its
// work and reload the snapshot.
func TestCommentThreadLinkChangeDoesNotReloadExactThreadUpdates(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	linker, _ := newMembershipDynamoReplica(t, f)
	other, _ := newMembershipDynamoReplica(t, f)
	if err := other.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	running := TaskEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: "asn-exact", State: AssignmentRunning, Type: EventAssignmentRunning, Message: "started"}
	if err := other.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, running); err != nil {
		t.Fatal(err)
	}
	var reads atomic.Int32
	f.mu.Lock()
	f.beforeSnapshotRead = func() { reads.Add(1) }
	f.mu.Unlock()
	progress := func(seq int) int32 {
		before := reads.Load()
		batch := AgentThreadProgressBatchRequest{AssignmentID: "asn-exact", TaskID: evidence.TaskID, Lines: []AgentThreadProgressLine{{Seq: seq, Message: "reading"}}}
		if _, err := other.RecordAIAgentThreadProgress(t.Context(), evidence.AgentID, batch); err != nil {
			t.Fatal(err)
		}
		return reads.Load() - before
	}
	baseline := progress(1)
	if _, _, err := linker.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-elsewhere", request); err != nil {
		t.Fatal(err)
	}
	if after := progress(2); after != baseline {
		t.Fatalf("a link change elsewhere forced %d snapshot reads, want %d", after, baseline)
	}
}

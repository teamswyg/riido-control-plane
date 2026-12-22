package riidoaiserver

import (
	"testing"
	"time"
)

// A stale replica's first projection attempt is rolled back; subscribers must
// receive the progress batch once, from the attempt that committed.
func TestCommentThreadLinkStaleReplicaProgressFansOutOnce(t *testing.T) {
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
	if _, _, err := registering.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-fanout", request); err != nil {
		t.Fatal(err)
	}
	batch := AgentThreadProgressBatchRequest{AssignmentID: "asn-fanout", TaskID: evidence.TaskID, Lines: []AgentThreadProgressLine{{Seq: 1, Message: "reading"}}}
	response, err := stale.RecordAIAgentThreadProgress(t.Context(), evidence.AgentID, batch)
	if err != nil {
		t.Fatal(err)
	}
	delivered := 0
	for drained := false; !drained; {
		select {
		case event := <-events:
			if event.EventType == response.Event.EventType {
				delivered++
			}
		case <-time.After(100 * time.Millisecond):
			drained = true
		}
	}
	if delivered != 1 {
		t.Fatalf("subscribers received the progress batch %d times", delivered)
	}
}

// Without links the snapshot carries no links part, exactly as an older
// replica writes it, so mixed-version writers keep the same part set.
func TestCommentThreadLinkPartAbsentWithoutLinks(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	client, _ := newMembershipDynamoReplica(t, f)
	evidence, request := commentThreadLinkFixture()
	if _, _, err := client.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-absent", request); err != nil {
		t.Fatal(err)
	}
	if err := client.ReleaseCommentThreadLink(t.Context(), "asn-absent"); err != nil {
		t.Fatal(err)
	}
	if hash, listed := client.snapshotStore.(*DynamoDBAIAgentClientSnapshot).partHashes[dynamoDBAIAgentClientSnapshotPartCommentThreadLinks]; listed {
		t.Fatalf("snapshot without links still lists the links part: %s", hash)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, item := range f.items {
		if dynamoDBAIAgentClientSnapshotPartName(item) == dynamoDBAIAgentClientSnapshotPartCommentThreadLinks {
			t.Fatal("cleared links item stayed in the table for an older binary to load")
		}
	}
}

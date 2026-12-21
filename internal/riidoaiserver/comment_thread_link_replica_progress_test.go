package riidoaiserver

import (
	"encoding/json"
	"testing"
	"time"
)

// /thread-progress reports a projection failure as a client error, so a stale
// replica reapplies the batch to the committed state instead of failing it.
func TestCommentThreadLinkStaleReplicaProgressRetriesServerSide(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	registering, _ := newMembershipDynamoReplica(t, f)
	stale, _ := newMembershipDynamoReplica(t, f)
	if err := stale.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	if err := registering.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-progress-replica", request); err != nil {
		t.Fatal(err)
	}
	batch := AgentThreadProgressBatchRequest{AssignmentID: "asn-progress-replica", TaskID: evidence.TaskID, Lines: []AgentThreadProgressLine{{Seq: 1, Message: "reading"}}}
	if _, err := stale.RecordAIAgentThreadProgress(t.Context(), evidence.AgentID, batch); err != nil {
		t.Fatalf("stale replica failed the progress batch: %v", err)
	}
	stale.mu.Lock()
	defer stale.mu.Unlock()
	if thread, ok := stale.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, "asn-progress-replica"); !ok || thread.ConversationID != "comment:root" {
		t.Fatalf("progress batch left the execution outside its comment: %+v", thread)
	}
}

// An old replica rewrites CURRENT without the links part and leaves its item.
// A new replica must not restore that orphan or keep its hash as a baseline.
func TestCommentThreadLinkOrphanPartIgnoredAfterOldWriter(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	writer, _ := newMembershipDynamoReplica(t, f)
	evidence, request := commentThreadLinkFixture()
	if err := writer.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-orphan", request); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	for _, item := range f.items {
		if item["sk"]["S"] != dynamoDBAIAgentClientSnapshotSK || item["part_hashes_json"]["S"] == "" {
			continue
		}
		var hashes map[string]json.RawMessage
		if err := json.Unmarshal([]byte(item["part_hashes_json"]["S"]), &hashes); err != nil {
			t.Fatal(err)
		}
		delete(hashes, dynamoDBAIAgentClientSnapshotPartCommentThreadLinks)
		body, _ := json.Marshal(hashes)
		item["part_hashes_json"] = map[string]string{"S": string(body)}
	}
	f.mu.Unlock()
	reader, _ := newMembershipDynamoReplica(t, f)
	if hash := reader.snapshotStore.(*DynamoDBAIAgentClientSnapshot).partHashes[dynamoDBAIAgentClientSnapshotPartCommentThreadLinks]; hash != "" && hash != emptyCommentThreadLinksPartHash {
		t.Fatalf("orphan links part became the save baseline: %s", hash)
	}
	reader.mu.Lock()
	defer reader.mu.Unlock()
	if len(reader.pendingCommentThreadLinks) != 0 {
		t.Fatalf("orphan links part was restored: %+v", reader.pendingCommentThreadLinks)
	}
}

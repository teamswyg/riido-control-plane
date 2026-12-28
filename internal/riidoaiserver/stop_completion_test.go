package riidoaiserver

import (
	"context"
	"reflect"
	"testing"
)

func TestCompletionAfterStopAcknowledgesCancellation(t *testing.T) {
	ops, req := lifecycleACKFixture(t, AssignmentCancelling)
	req.EventType, req.State = EventAssignmentCompleted, AssignmentCompleted
	req.ProviderSessionID = "late-session"
	req.Metadata["result"] = "late-output"
	ops.conflictsRemaining = 1
	ctx := context.Background()
	store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	defer store.Close()
	ack, err := store.RecordAgentEvent(ctx, "agent", req)
	if err != nil {
		t.Fatal(err)
	}
	if ack.Assignment.State != AssignmentCancelled || ack.Event.Type != EventAssignmentCancelled || ack.Event.State != AssignmentCancelled || len(ops.records) != 1 {
		t.Fatalf("stop did not win: %+v", ack)
	}
	if ack.Assignment.ProviderSessionID != "" || ack.Event.Metadata["result"] != "" || ack.Event.Message == "" || ack.Event.Message == req.Message {
		t.Fatal("late completion leaked into cancellation")
	}
	item, err := assignmentProjectionDynamoDBItem(ops.records[0])
	if err != nil {
		t.Fatal(err)
	}
	saved, err := assignmentProjectionFromDynamoDBItem(item)
	if err != nil {
		t.Fatal(err)
	}
	restored := &conditionalTestOperations{projection: AssignmentProjection(saved)}
	replica := NewStoreWithConfig(StoreConfig{OperationStore: restored})
	defer replica.Close()
	replay, err := replica.RecordAgentEvent(ctx, "agent", req)
	if err != nil || !reflect.DeepEqual(ack, replay) || len(restored.records) != 0 {
		t.Fatalf("replay changed: %+v %v", replay, err)
	}
	req.Message = "different"
	if _, err := replica.RecordAgentEvent(ctx, "agent", req); err == nil {
		t.Fatal("same key accepted a different payload")
	}
}

func TestStopDoesNotAcceptUnrelatedEvents(t *testing.T) {
	ops, req := lifecycleACKFixture(t, AssignmentCancelling)
	store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	defer store.Close()
	req.EventType, req.State = EventAssignmentRunning, AssignmentRunning
	if _, err := store.RecordAgentEvent(context.Background(), "agent", req); err == nil {
		t.Fatal("running revived a stopped execution")
	}
	req.EventType, req.State = EventAssignmentCompleted, AssignmentCompleted
	req.Metadata["lease_token"] = "another-lease"
	if _, err := store.RecordAgentEvent(context.Background(), "agent", req); err == nil || len(ops.records) != 0 {
		t.Fatal("wrong lease closed cancellation")
	}
}

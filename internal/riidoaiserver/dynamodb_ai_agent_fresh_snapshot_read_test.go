package riidoaiserver

import (
	"context"
	"reflect"
	"testing"
)

func TestFreshMembershipSnapshotReadsOneAtomicSnapshot(t *testing.T) {
	now := fixedSnapshotTestNow()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	if err := f.store.SaveAIAgentClientSnapshot(context.Background(), snapshotTestRecord(now)); err != nil {
		t.Fatal(err)
	}
	expected, ok, err := f.store.LoadAIAgentClientSnapshot(context.Background())
	if err != nil || !ok {
		t.Fatalf("baseline found=%v err=%v", ok, err)
	}
	drainSnapshotRequests(f.requests)
	ctx := context.WithValue(context.Background(), taskAgentFreshSnapshotContextKey{}, true)
	loaded, ok, err := f.store.LoadAIAgentClientSnapshot(ctx)
	if err != nil || !ok {
		t.Fatalf("fresh snapshot found=%v err=%v", ok, err)
	}
	if !reflect.DeepEqual(loaded, expected) {
		t.Fatal("fresh atomic read changed the snapshot")
	}
	queries, atomicReads, writes := 0, 0, 0
	for len(f.requests) > 0 {
		req := <-f.requests
		switch req.header.Get("X-Amz-Target") {
		case dynamoDBQueryTarget:
			queries++
		case dynamoDBSnapshotTransactGetTarget:
			atomicReads++
		default:
			writes++
		}
	}
	if queries != 0 || atomicReads != 1 || writes != 0 {
		t.Fatalf("fresh snapshot requests: queries=%d atomic_reads=%d writes=%d; want 0/1/0", queries, atomicReads, writes)
	}
}

func TestFreshMembershipSnapshotMissingIsNotFound(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	ctx := context.WithValue(context.Background(), taskAgentFreshSnapshotContextKey{}, true)
	_, found, err := f.store.LoadAIAgentClientSnapshot(ctx)
	if err != nil || found {
		t.Fatalf("missing snapshot found=%v err=%v", found, err)
	}
}

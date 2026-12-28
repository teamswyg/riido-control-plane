package riidoaiserver

import (
	"sync"
	"testing"
)

// Simulate subscribers that all observed a cold part before any could decode it.
func parallelHistoryRead(tb testing.TB, n int) func() []*AIAgentTaskThreadRecord {
	tb.Helper()
	snap, _ := syncHistoryFixture(n)
	items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snap, nil)
	if err != nil {
		tb.Fatal(err)
	}
	const name = dynamoDBAIAgentClientSnapshotPartTaskThreads
	item := dynamoDBAIAgentClientSnapshotItemsByPart(items)[name]
	hash := dynamoDBStringValue(item, "part_hash")
	return func() []*AIAgentTaskThreadRecord {
		var index taskReadIndex
		var wg sync.WaitGroup
		refs := make([]*AIAgentTaskThreadRecord, 8)
		for i := range refs {
			wg.Go(func() {
				r := &taskReadRequest{index: &index, full: true, hits: map[string]*taskPartIndex{}}
				var view AIAgentClientSnapshot
				if err := r.decode(name, hash, item, items, &view); err != nil {
					tb.Error(err)
					return
				}
				refs[i] = &view.TaskThreads["thread-0"][0]
			})
		}
		wg.Wait()
		return refs
	}
}

func TestConcurrentHistoryMissSharesVerifiedRows(t *testing.T) {
	rows := parallelHistoryRead(t, 10)()
	for _, row := range rows {
		if row == nil || row != rows[0] {
			t.Fatal("decoded the same immutable history more than once")
		}
	}
}

func BenchmarkConcurrentHistoryMiss(b *testing.B) {
	read := parallelHistoryRead(b, 1600)
	for b.Loop() {
		read()
	}
}

func TestStaleHistoryRepairRestartsBeforeReload(t *testing.T) {
	// A closed store would reject any reload. A stale repair must only request a retry.
	done := make(chan struct{})
	close(done)
	s := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: &DynamoDBAIAgentClientSnapshot{done: done}, version: 3}
	changed, retry, err := s.commitThreadHistoryRepairs(t.Context(), AuthorizationResult{}, "task", nil, 2, nil)
	if changed || !retry || err != nil || s.version != 3 {
		t.Fatalf("stale repair changed=%v retry=%v err=%v", changed, retry, err)
	}
}

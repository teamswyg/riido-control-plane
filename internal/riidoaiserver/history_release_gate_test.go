package riidoaiserver

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// Exercise the native snapshot HTTP adapter, including a cold generation and
// a single-task mutation while the same replica is serving concurrent readers.
func TestHistoryReleaseGate(t *testing.T) {
	if testing.Short() {
		t.Skip("full release workload")
	}
	f := newMembershipSharedDynamoFixture(t)
	snapshot, principal := syncHistoryFixture(1600)
	snapshot.Version = 1
	var cache taskHistoryCache
	seed := func(previous map[string]string) map[string]string {
		items, hashes, _, err := cache.encodeSplit(snapshot, previous)
		if err != nil {
			t.Fatal(err)
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		changed := 0
		for _, item := range items {
			key := membershipDynamoKey(item)
			if f.items[key] == nil && dynamoDBStringValue(item, "pk") == conversationChunkPK {
				changed++
			}
			f.items[key] = item
		}
		if previous != nil && changed != 1 {
			t.Fatalf("one task produced %d new bodies", changed)
		}
		return hashes
	}
	hashes := seed(nil)
	db := newSnapshotDynamoDBStore(t, time.Now().UTC(), f.server.URL, nil)
	defer db.Close()
	client := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: db}
	for wave := range 3 {
		if wave == 1 {
			snapshot.Version++
			snapshot.TaskThreads["thread-0"][0].RunID = "updated"
			seed(hashes)
		}
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		var wg sync.WaitGroup
		for i := range 32 {
			wg.Go(func() {
				task := fmt.Sprintf("thread-%d", i)
				h, err := client.ListAIAgentTaskThreadHistory(ctx, principal, task)
				if err != nil || len(h.Threads) != 1 || h.Threads[0].TaskID != task || h.Threads[0].RunID != snapshot.TaskThreads[task][0].RunID {
					t.Errorf("wave %d reader %d: count=%d err=%v", wave, i, len(h.Threads), err)
				}
			})
		}
		wg.Wait()
		cancel()
		elapsed := time.Since(start)
		t.Logf("tasks=1600 lines=56000 concurrent=32 wave=%d elapsed=%s", wave, elapsed)
		if elapsed > 3*time.Second {
			t.Fatal("concurrent history read budget exceeded")
		}
	}
}

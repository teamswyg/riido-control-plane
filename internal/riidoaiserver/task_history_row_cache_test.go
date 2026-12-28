package riidoaiserver

import (
	"bytes"
	"encoding/json"
	"sync"
	"testing"
)

func TestHistoryRowCacheOwnsMutableInputAndMatchesCanonicalJSON(t *testing.T) {
	var cache taskHistoryCache
	snapshot, _ := syncHistoryFixture(2)
	threads := snapshot.TaskThreads["thread-0"]
	threads[0].AgentSnapshot = &AIAgentTaskThreadAgentSnapshot{Name: "before"}
	source := "before"
	threads[0].ReactionSourceMessageID = &source
	threads[0].Lines[0].MessageArgs = map[string]string{"detail": "before"}
	threads[0].Lines[0].displayMessage = "original display"
	for _, mutate := range []func(){
		func() {},
		func() { threads[0].Lines[0].Message = "new body" },
		func() { threads[0].Lines[0].displayMessage = "updated display" },
		func() { threads[0].Lines[0].MessageArgs["detail"] = "after" },
		func() { threads[0].Message = "new result" },
		func() { threads[0].AgentSnapshot.Name = "after" },
		func() { source = "after" },
	} {
		mutate()
		actual, err := cachedHistoryRow(&cache, "threads", "task", threads)
		want, wantErr := json.Marshal(map[string][]AIAgentTaskThreadRecord{"task": threads})
		if err != nil || wantErr != nil || !bytes.Equal(actual, want) {
			t.Fatal("cached encoding differs after input mutation", err, wantErr)
		}
		again, err := cachedHistoryRow(&cache, "threads", "task", threads)
		if err != nil || &actual[0] != &again[0] {
			t.Fatal("unchanged row was encoded again", err)
		}
	}
}

func TestHistoryRowCacheSeparatesPartsAndHandlesEviction(t *testing.T) {
	var cache taskHistoryCache
	var nilThreads []AIAgentTaskThreadRecord
	emptyThreads := []AIAgentTaskThreadRecord{}
	for _, input := range []struct {
		part string
		rows []AIAgentTaskThreadRecord
	}{
		{"threads", nilThreads}, {"messages", emptyThreads}, {"threads", emptyThreads},
	} {
		got, err := cachedHistoryRow(&cache, input.part, "same", input.rows)
		want, _ := json.Marshal(map[string][]AIAgentTaskThreadRecord{"same": input.rows})
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal("part or nil/empty collision", err)
		}
	}
	cache.rowBytes = 32 << 20
	if _, err := cachedHistoryRow(&cache, "threads", "next", nilThreads); err != nil || len(cache.rows) != 1 {
		t.Fatal("bounded cache did not evict", err)
	}
	var workers sync.WaitGroup
	for range 8 {
		workers.Go(func() {
			for range 20 {
				if _, err := cachedHistoryRow(&cache, "threads", "next", nilThreads); err != nil {
					t.Error(err)
				}
			}
		})
	}
	workers.Wait()
}

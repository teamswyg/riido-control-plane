package riidoaiserver

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestChunkStageBoundsConcurrencyAndPublishesAfterAllChunks(t *testing.T) {
	entered := make(chan struct{}, 8)
	release := make(chan struct{})
	var active, peak, chunks, manifests atomic.Int32
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Amz-Target") == dynamoDBPutItemTarget {
			count := active.Add(1)
			for old := peak.Load(); count > old; old = peak.Load() {
				if peak.CompareAndSwap(old, count) {
					break
				}
			}
			entered <- struct{}{}
			<-release
			active.Add(-1)
			chunks.Add(1)
		} else {
			if chunks.Load() != 4 {
				t.Error("manifest published before every chunk completed")
			}
			manifests.Add(1)
		}
		_, _ = w.Write([]byte("{}"))
	}))
	defer endpoint.Close()
	store := newSnapshotDynamoDBStore(t, fixedSnapshotTestNow(), endpoint.URL, nil)
	defer store.Close()
	items := []map[string]map[string]string{}
	for i := range 4 {
		items = append(items, map[string]map[string]string{"pk": {"S": conversationChunkPK}, "sk": {"S": fmt.Sprint(i)}})
	}
	items = append(items, items[0], map[string]map[string]string{"pk": {"S": dynamoDBAIAgentClientSnapshotPK}, "sk": {"S": dynamoDBAIAgentClientSnapshotSK}})
	done := make(chan error, 1)
	go func() {
		done <- store.putSnapshotTransaction(t.Context(), items, 0, AWSCredentials{AccessKeyID: "AKID", SecretAccessKey: "SECRET"})
	}()
	for range 2 {
		select {
		case <-entered:
		case <-time.After(time.Second):
			close(release)
			<-done
			t.Fatal("parallel chunk writes not started")
		}
	}
	if manifests.Load() != 0 {
		t.Error("manifest visible during chunk staging")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if chunks.Load() != 4 || manifests.Load() != 1 || peak.Load() > 2 {
		t.Fatalf("chunks=%d manifests=%d peak=%d; want 4/1/at most 2", chunks.Load(), manifests.Load(), peak.Load())
	}
}

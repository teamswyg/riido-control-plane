package riidoaiserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestChunkStageCancellationStopsAndJoinsWorkers(t *testing.T) {
	entered := make(chan struct{}, 4)
	exited := make(chan struct{}, 4)
	abort := make(chan struct{})
	var calls atomic.Int32
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		calls.Add(1)
		entered <- struct{}{}
		select {
		case <-r.Context().Done():
		case <-abort:
		}
		exited <- struct{}{}
	}))
	defer endpoint.Close()
	defer close(abort)
	store := newSnapshotDynamoDBStore(t, fixedSnapshotTestNow(), endpoint.URL, nil)
	defer store.Close()
	items := []map[string]map[string]string{}
	for i := range 4 {
		items = append(items, map[string]map[string]string{"pk": {"S": conversationChunkPK}, "sk": {"S": fmt.Sprint(i)}})
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := store.stageConversationChunks(ctx, items, AWSCredentials{AccessKeyID: "AKID", SecretAccessKey: "SECRET"})
		done <- err
	}()
	for range 2 {
		select {
		case <-entered:
		case <-time.After(time.Second):
			cancel()
			<-done
			t.Fatal("workers did not enter")
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel error=%v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("workers did not stop")
	}
	for range 2 {
		select {
		case <-exited:
		case <-time.After(time.Second):
			t.Fatal("HTTP write remained in flight")
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("queued writes continued after cancel: calls=%d", calls.Load())
	}
}

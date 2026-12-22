package riidoaiserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

type chunkStageCancellationTransport func(*http.Request) (*http.Response, error)

func (f chunkStageCancellationTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	return f(r)
}

func TestChunkStageCancellationStopsAndJoinsWorkers(t *testing.T) {
	entered := make(chan struct{}, 4)
	exited := make(chan struct{}, 4)
	var calls atomic.Int32
	transport := chunkStageCancellationTransport(func(r *http.Request) (*http.Response, error) {
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			return nil, err
		}
		calls.Add(1)
		entered <- struct{}{}
		<-r.Context().Done()
		exited <- struct{}{}
		return nil, r.Context().Err()
	})
	store := &DynamoDBAIAgentClientSnapshot{
		endpoint:     "https://snapshot.example.invalid",
		endpointHost: "snapshot.example.invalid",
		region:       "us-east-1",
		tableName:    "example-snapshots",
		httpClient:   &http.Client{Transport: transport},
		now:          fixedSnapshotTestNow,
	}
	items := []map[string]map[string]string{}
	for i := range 4 {
		items = append(items, map[string]map[string]string{"pk": {"S": conversationChunkPK}, "sk": {"S": fmt.Sprint(i)}})
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := store.stageConversationChunks(ctx, items, AWSCredentials{AccessKeyID: "example-key", SecretAccessKey: "example-secret"})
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

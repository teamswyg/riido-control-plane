package riidoaiserver

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestChunkStageDoesNotSerializeIndependentWrites(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	store := newConversationMemoryStore(t, fixedSnapshotTestNow(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
		_, _ = w.Write([]byte("{}"))
	}), nil)
	items := []map[string]map[string]string{}
	for i := 0; i < 2; i++ {
		items = append(items, map[string]map[string]string{"pk": {"S": conversationChunkPK}, "sk": {"S": fmt.Sprint(i)}})
	}
	done := make(chan error, 1)
	go func() {
		_, err := store.stageConversationChunks(context.Background(), items, AWSCredentials{AccessKeyID: "AKID", SecretAccessKey: "SECRET"})
		done <- err
	}()
	received := 0
	timer := time.NewTimer(300 * time.Millisecond)
	defer timer.Stop()
loop:
	for received < 2 {
		select {
		case <-entered:
			received++
		case <-timer.C:
			break loop
		}
	}
	close(release)
	err := <-done
	if err != nil {
		t.Fatal(err)
	}
	if received != 2 {
		t.Fatalf("independent chunk writes serialized: entered=%d want 2 before first completes", received)
	}
}

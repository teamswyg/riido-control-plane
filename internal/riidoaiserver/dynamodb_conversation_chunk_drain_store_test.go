package riidoaiserver

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func newChunkDrainStore(t *testing.T) (*DynamoDBAIAgentClientSnapshot, *chunkDrainTransport) {
	t.Helper()
	f := &chunkDrainTransport{entered: make(chan struct{}), failed: make(chan struct{}), release: make(chan struct{})}
	store := &DynamoDBAIAgentClientSnapshot{
		endpoint:     "https://snapshot.example.invalid",
		endpointHost: "snapshot.example.invalid",
		region:       "us-east-1",
		tableName:    "example-snapshots",
		httpClient:   &http.Client{Transport: f},
		now:          fixedSnapshotTestNow,
	}
	t.Cleanup(f.unblock)
	return store, f
}

func startChunkDrainTransaction(ctx context.Context, store *DynamoDBAIAgentClientSnapshot) <-chan error {
	items := []map[string]map[string]string{}
	for i := range 4 {
		items = append(items, map[string]map[string]string{"pk": {"S": conversationChunkPK}, "sk": {"S": fmt.Sprint(i)}})
	}
	items = append(items, map[string]map[string]string{"pk": {"S": dynamoDBAIAgentClientSnapshotPK}, "sk": {"S": dynamoDBAIAgentClientSnapshotSK}})
	done := make(chan error, 1)
	go func() {
		done <- store.putSnapshotTransaction(ctx, items, 0, AWSCredentials{AccessKeyID: "example-key", SecretAccessKey: "example-secret"})
	}()
	return done
}

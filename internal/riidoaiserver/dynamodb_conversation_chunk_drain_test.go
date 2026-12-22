package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestChunkStageFailureDrainsInflightUploadsBeforeReturning(t *testing.T) {
	store, transport := newChunkDrainStore(t)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	done := startChunkDrainTransaction(ctx, store)
	select {
	case <-transport.failed:
	case <-ctx.Done():
		t.Fatal("parallel uploads did not start")
	}
	select {
	case err := <-done:
		t.Fatalf("returned before sibling upload finished: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	transport.unblock()
	select {
	case err := <-done:
		if !errors.Is(err, errChunkUploadRejected) {
			t.Fatalf("lost original upload error: %v", err)
		}
	case <-ctx.Done():
		t.Fatal("failed staging did not join workers")
	}
	if !transport.uploaded.Load() || transport.calls.Load() != 2 {
		t.Fatalf("uploaded=%v calls=%d; want a complete sibling body and no queued writes or manifest", transport.uploaded.Load(), transport.calls.Load())
	}
}

func TestChunkStageFailureStillHonorsCallerCancellation(t *testing.T) {
	store, transport := newChunkDrainStore(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := startChunkDrainTransaction(ctx, store)
	select {
	case <-transport.failed:
	case <-time.After(3 * time.Second):
		t.Fatal("parallel uploads did not start")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("canceled staging was acknowledged")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("caller cancellation did not stop uploads")
	}
	if transport.uploaded.Load() || transport.calls.Load() != 2 {
		t.Fatalf("uploaded=%v calls=%d after caller cancellation", transport.uploaded.Load(), transport.calls.Load())
	}
}

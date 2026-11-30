package riidoaiserver

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestSnapshotReadLockUnderQueuedWriters(t *testing.T) {
	store := &PersistentAIAgentClientStore{}
	stop := make(chan struct{})
	var writers sync.WaitGroup
	store.operationMu.Lock()
	for range 16 {
		writers.Add(1)
		go func() {
			defer writers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				store.operationMu.Lock()
				time.Sleep(time.Millisecond)
				store.operationMu.Unlock()
			}
		}()
	}
	time.Sleep(20 * time.Millisecond)
	store.operationMu.Unlock()
	time.Sleep(5 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	started := time.Now()
	err := store.lockOperationContext(ctx)
	elapsed := time.Since(started)
	if err == nil {
		store.operationMu.Unlock()
	}
	close(stop)
	writers.Wait()
	t.Logf("read lock: elapsed=%s err=%v", elapsed, err)
	if err != nil {
		t.Fatalf("read starved behind queued snapshot writers: %v", err)
	}
}

func TestSnapshotOperationLockSerializesOrdinaryAndContextWaiters(t *testing.T) {
	var mu aiAgentOperationMutex
	var workers sync.WaitGroup
	count := 0
	for worker := range 8 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range 50 {
				if worker%2 == 0 {
					mu.Lock()
				} else if err := mu.lockContext(context.Background()); err != nil {
					t.Errorf("context lock: %v", err)
					return
				}
				count++
				mu.Unlock()
			}
		}()
	}
	workers.Wait()
	if count != 400 {
		t.Fatalf("serialized count=%d want 400", count)
	}
}

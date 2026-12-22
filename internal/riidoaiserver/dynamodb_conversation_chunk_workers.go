package riidoaiserver

import (
	"context"
	"sync"
)

// Immutable chunks become visible only after all writes finish. Keep the
// concurrency small so snapshot writes do not create an unbounded request burst.
func (s *DynamoDBAIAgentClientSnapshot) putConversationChunks(ctx context.Context, items []map[string]map[string]string, credentials AWSCredentials) error {
	if len(items) == 0 {
		return nil
	}
	queueCtx, stopQueue := context.WithCancelCause(ctx)
	defer stopQueue(nil)
	jobs := make(chan map[string]map[string]string, len(items))
	for _, item := range items {
		jobs <- item
	}
	close(jobs)
	var workers sync.WaitGroup
	for range min(2, len(items)) {
		workers.Go(func() {
			for item := range jobs {
				if queueCtx.Err() != nil {
					return
				}
				// A failed chunk stops queued work without truncating sibling uploads.
				// The caller context still cancels every request already in flight.
				if err := s.putSnapshotItem(ctx, item, credentials); err != nil {
					stopQueue(err)
					return
				}
			}
		})
	}
	workers.Wait()
	return context.Cause(queueCtx)
}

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
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	jobs := make(chan map[string]map[string]string, len(items))
	for _, item := range items {
		jobs <- item
	}
	close(jobs)
	var workers sync.WaitGroup
	for range min(2, len(items)) {
		workers.Go(func() {
			for item := range jobs {
				if ctx.Err() != nil {
					return
				}
				if err := s.putSnapshotItem(ctx, item, credentials); err != nil {
					cancel(err)
					return
				}
				s.history.remember(dynamoDBStringValue(item, "sk"))
			}
		})
	}
	workers.Wait()
	return context.Cause(ctx)
}

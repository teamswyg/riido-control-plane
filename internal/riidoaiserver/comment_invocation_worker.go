package riidoaiserver

import (
	"context"
	"log"
	"time"
)

// The invocation outcome is the durable queue. Workers may race: dispatch uses
// the same publication gate and source/target receipt as terminal HTTP replay.
// Stop joins the worker before the stores and authorization adapters close.
func (s Server) StartPendingCommentInvocations() func() {
	if _, ok := s.aiAgent.(pendingCommentInvocationReader); !ok || s.assignment == nil || s.config.CommentDelivery.Key == "" || s.config.CommentDelivery.Validate() != nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		cursor := ""
		for {
			var err error
			cursor, err = s.retryPendingCommentInvocations(ctx, cursor)
			if err != nil && ctx.Err() == nil {
				log.Print("event=comment_handoff_retry_pending")
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return func() { cancel(); <-done }
}

func (s Server) retryPendingCommentInvocations(ctx context.Context, cursor string) (string, error) {
	reader, ok := s.aiAgent.(pendingCommentInvocationReader)
	if !ok {
		return "", nil
	}
	readCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	events, next, err := reader.listPendingCommentInvocations(readCtx, cursor, 32)
	cancel()
	if err != nil {
		return cursor, err
	}
	var lastErr error
	for _, event := range events {
		if err := ctx.Err(); err != nil {
			return cursor, err
		}
		attempt, cancel := context.WithTimeout(ctx, 15*time.Second)
		err = s.dispatchCommentMentions(attempt, event)
		cancel()
		if err != nil {
			lastErr = err
		}
	}
	return next, lastErr
}

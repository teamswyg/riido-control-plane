package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCommentPublicationOperationsLeaveCancelledLockQueue(t *testing.T) {
	for _, operation := range []string{"publication", "receipt", "progress"} {
		t.Run(operation, func(t *testing.T) {
			store := &PersistentAIAgentClientStore{}
			store.operationMu.Lock()
			defer store.operationMu.Unlock()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			done := make(chan error, 1)
			go func() {
				var err error
				switch operation {
				case "publication":
					_, err = store.CreateAIAgentTaskAgentAssignment(ctx, AuthorizationResult{}, "task", AssignAIAgentTaskRequest{})
				case "receipt":
					_, _, err = store.FindTaskRequestReceipt(ctx, AuthorizationResult{}, "task", AssignAIAgentTaskRequest{})
				case "progress":
					err = store.RecordAIAgentAssignmentEvent(ctx, "agent", AgentEventRequest{}, TaskEvent{})
				}
				done <- err
			}()
			cancel()
			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("cancelled operation returned %v", err)
				}
			case <-time.After(time.Second):
				t.Fatal("cancelled operation stayed in the snapshot queue")
			}
		})
	}
}

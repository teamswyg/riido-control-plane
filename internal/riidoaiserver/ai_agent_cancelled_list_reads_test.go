package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCancelledListReadsLeaveSnapshotLockQueue(t *testing.T) {
	for _, name := range []string{"profiles", "history", "threads", "run lookup", "editability"} {
		for _, cancelAfterQueue := range []bool{false, true} {
			t.Run(name+map[bool]string{false: " already cancelled", true: " cancelled while queued"}[cancelAfterQueue], func(t *testing.T) {
				store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore()}
				store.operationMu.Lock()
				locked := true
				defer func() {
					if locked {
						store.operationMu.Unlock()
					}
				}()
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if !cancelAfterQueue {
					cancel()
				}
				result := make(chan error, 1)
				entered := make(chan struct{})
				go func() {
					close(entered)
					var err error
					switch name {
					case "profiles":
						_, err = store.ListWorkspaceAssignedAgentProfiles(ctx, AuthorizationResult{})
					case "history":
						_, err = store.ListAIAgentTaskThreadHistory(ctx, AuthorizationResult{}, "task")
					case "threads":
						_, err = store.ListAIAgentTaskThreads(ctx, AuthorizationResult{}, "task")
					case "run lookup":
						_, err = store.FindAIAgentTaskThreadByRunID(ctx, "workspace", "run")
					case "editability":
						_, err = store.GetAIAgentEditability(ctx, AuthorizationResult{}, "agent")
					}
					result <- err
				}()
				<-entered
				if cancelAfterQueue {
					time.Sleep(10 * time.Millisecond)
					cancel()
				}
				select {
				case err := <-result:
					if !errors.Is(err, context.Canceled) {
						t.Fatalf("cancelled read returned %v", err)
					}
				case <-time.After(250 * time.Millisecond):
					store.operationMu.Unlock()
					locked = false
					<-result
					t.Fatal("cancelled read waited for unrelated snapshot operation")
				}
			})
		}
	}
}

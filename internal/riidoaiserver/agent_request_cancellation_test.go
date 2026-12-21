package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAgentRequestLeavesBusyWriterOnCancellation(t *testing.T) {
	s := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore()}
	principal := AuthorizationResult{PrincipalID: "user", WorkspaceID: "workspace"}
	for name, run := range map[string]func(context.Context) error{
		"credential": func(ctx context.Context) error {
			_, err := s.ConnectAIAgentDeviceWithCredential(ctx, principal, "id", "test")
			return err
		},
		"machine": func(ctx context.Context) error {
			_, err := s.ConnectAIAgentDevice(ctx, principal, "machine")
			return err
		},
		"assign": func(ctx context.Context) error {
			_, err := s.AssignAIAgentTask(ctx, principal, "task", AssignAIAgentTaskRequest{})
			return err
		},
		"subscribe": func(ctx context.Context) error {
			_, _, _, err := s.SubscribeAIAgentClientEvents(ctx, principal)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			s.operationMu.Lock()
			defer s.operationMu.Unlock()
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
			defer cancel()
			result := make(chan error, 1)
			go func() { result <- run(ctx) }()
			select {
			case err := <-result:
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("expected deadline, got %v", err)
				}
			case <-time.After(time.Second):
				t.Fatal("request still queued after timeout")
			}
		})
	}
}

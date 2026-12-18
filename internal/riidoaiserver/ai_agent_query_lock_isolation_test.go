package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

func TestNativeBootstrapAndHistoryReadOutsideWriterLock(t *testing.T) {
	now := time.Now().UTC()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{ThreadID: "thread", TaskID: "task", AgentID: "agent-a", WorkStatus: AgentWorkStatusCompleted, AssignmentState: AgentAssignmentStateCompleted, StartedAt: now, ResultMessage: "kept result"}}
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f.store}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: snapshot.WorkspaceID}
	for _, kind := range []string{"bootstrap", "history", "threads", "reconcile"} {
		t.Run(kind, func(t *testing.T) {
			store.operationMu.Lock()
			defer store.operationMu.Unlock()
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			var err error
			switch kind {
			case "bootstrap":
				_, err = store.BootstrapAIAgentClient(ctx, principal, ClientKindWeb)
			case "history":
				_, err = store.ListAIAgentTaskThreadHistory(ctx, principal, "task")
			case "threads":
				_, err = store.ListAIAgentTaskThreads(ctx, principal, "task")
			case "reconcile":
				_, err = store.ReconcileAIAgentActiveThreadProjections(ctx, principal, "task", historyProjectionReaderFunc(func(context.Context, string) (AssignmentProjection, bool, error) {
					return AssignmentProjection{}, false, nil
				}))
			}
			if err != nil {
				t.Fatalf("read waited for writer: %v", err)
			}
		})
	}
}

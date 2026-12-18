package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

type historyProjectionReaderFunc func(context.Context, string) (AssignmentProjection, bool, error)

func (f historyProjectionReaderFunc) LoadAssignmentProjection(ctx context.Context, id string) (AssignmentProjection, bool, error) {
	return f(ctx, id)
}

func TestHistoryReconcileRevalidatesChangedAssignment(t *testing.T) {
	base := NewDevelopmentAIAgentClientStore()
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	const taskID, agentID = "history-fence", "agent-public-openclaw"
	if _, err := base.AssignAIAgentTask(t.Context(), principal, taskID, AssignAIAgentTaskRequest{
		AgentID: agentID, AssignmentID: "old-assignment",
	}); err != nil {
		t.Fatal(err)
	}
	var calls []string
	reader := historyProjectionReaderFunc(func(_ context.Context, id string) (AssignmentProjection, bool, error) {
		calls = append(calls, id)
		if id != "old-assignment" {
			short, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			if err := store.operationMu.lockContext(short); err != nil {
				return AssignmentProjection{}, false, err
			}
			store.operationMu.Unlock()
			return AssignmentProjection{}, false, nil
		}
		store.operationMu.Lock()
		base.mu.Lock()
		base.taskThreads[taskID][0].AssignmentID = "new-assignment"
		base.mu.Unlock()
		store.version++
		store.operationMu.Unlock()
		return AssignmentProjection{Assignment: Assignment{
			ID: id, TaskID: taskID, AgentID: agentID, State: AssignmentCompleted,
		}}, true, nil
	})
	changed, err := store.reconcileThreadHistoryProjections(t.Context(), principal, taskID, reader, nil)
	if err != nil || changed || len(calls) != 2 || calls[1] != "new-assignment" {
		t.Fatalf("stale projection was not discarded: changed=%t calls=%v err=%v", changed, calls, err)
	}
	thread := base.taskThreads[taskID][0]
	if thread.AssignmentID != "new-assignment" || !taskThreadHasActiveStream(thread) {
		t.Fatalf("new assignment changed: %s, %s", thread.AssignmentID, thread.AssignmentState)
	}
}

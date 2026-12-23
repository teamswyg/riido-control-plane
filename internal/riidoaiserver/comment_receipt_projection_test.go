package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCommentReceiptWhileWriterBlocked(t *testing.T) {
	now := time.Now().UTC()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	snapshot := snapshotTestRecord(now)
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}
	req := AssignAIAgentTaskRequest{AgentID: "agent-a", RequestID: "comment:one"}
	key := taskRequestReceiptKey(principal, "task", req)
	snapshot.TaskRequestReceipts = map[string]taskRequestReceipt{key: {AIAgentTaskActionResponse: AIAgentTaskActionResponse{AssignmentID: "assignment", ThreadID: "old"}}}
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{AgentID: "agent-a", ThreadID: "current", TaskID: "task", AssignmentID: "assignment", AssignmentState: AgentAssignmentStateCompleted, StartedAt: now}}
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f.store}
	store.operationMu.Lock()
	defer store.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	fresh := req
	fresh.RequestID = "comment:two"
	if _, found, err := store.FindTaskRequestReceipt(ctx, principal, "task", fresh); found || err != nil {
		t.Fatalf("new mention blocked or reported as duplicate: %v", err)
	}
	response, found, err := store.FindTaskRequestReceipt(ctx, principal, "task", req)
	if err != nil || !found || response.ThreadID != "current" {
		t.Fatalf("missing existing receipt or stale thread: %+v %v", response, err)
	}
	principal.PrincipalID = "other"
	if _, _, err := store.FindTaskRequestReceipt(ctx, principal, "task", req); !errors.Is(err, ErrAIAgentNotFound) {
		t.Fatalf("private agent visible: %v", err)
	}
}

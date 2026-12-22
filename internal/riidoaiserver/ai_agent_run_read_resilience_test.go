package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCommittedRunLookupDoesNotWaitForWriter(t *testing.T) {
	now := time.Now().UTC()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{RunID: "run", ThreadID: "thread", TaskID: "task", AgentID: "agent-a", AssignmentID: "assignment", StartedAt: now}}
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f.store}
	store.operationMu.Lock()
	defer store.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	got, err := store.FindAIAgentTaskThreadByRunID(ctx, "workspace-dev", "run")
	if err != nil || got.ThreadID != "thread" || got.AssignmentID != "assignment" || got.AgentID != "agent-a" {
		t.Fatalf("committed identity unavailable: %v", err)
	}
	if _, err := store.FindAIAgentTaskThreadByRunID(ctx, "other", "run"); !errors.Is(err, ErrAIAgentNotFound) {
		t.Fatalf("workspace boundary: %v", err)
	}
	if len(store.taskThreads["task"]) != 0 {
		t.Fatal("published partial snapshot to writer")
	}
}

type timedRunReader struct {
	*runReadsTestContext
	next error
}

func (r *timedRunReader) GetAIAgentTaskContextForRequest(ctx context.Context, req AIAgentTaskContextRequest) (AIAgentTaskContext, error) {
	value, err := r.runReadsTestContext.GetAIAgentTaskContextForRequest(ctx, req)
	r.err = r.next
	return value, err
}

func TestRunReadScopeBudgetRecovery(t *testing.T) {
	timeout := latestTaskDocumentError{taskReadScopeError{withFailureStage("read_scope", context.DeadlineExceeded)}}
	for _, tc := range []struct {
		first, second    error
		status, attempts int
	}{
		{timeout, nil, 200, 2},
		{timeout, timeout, 503, 2},
		{timeout, ErrAuthorizationForbidden, 403, 2},
		{ErrAuthorizationForbidden, nil, 403, 1},
		{context.Canceled, nil, 503, 1},
		{errors.New("unavailable"), nil, 503, 1},
	} {
		server, c, _ := runReadsTestServer(t, nil)
		c.err = tc.first
		server.taskContext = &timedRunReader{c, tc.second}
		res := runReadsRequest(server, "/v1/client/ai-agent/runs/run/reads")
		if res.Code != tc.status || len(c.requests) != tc.attempts {
			t.Errorf("%v then %v: status=%d attempts=%d", tc.first, tc.second, res.Code, len(c.requests))
		}
		for _, r := range c.requests {
			if r.BearerToken != "viewer-token" || r.ComponentID != "task" || r.WorkspaceID != defaultAIAgentClientWorkspaceID {
				t.Fatal("lost viewer or scope")
			}
		}
	}
}

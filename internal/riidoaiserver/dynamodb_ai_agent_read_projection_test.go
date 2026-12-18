package riidoaiserver

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestNativeReadProjectionsMatchFullCommittedSnapshotAndReadOnlyTheirParts(t *testing.T) {
	now := time.Now().UTC()
	f := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer f.close()
	snapshot := snapshotTestRecord(now)
	snapshot.TaskThreads["task"] = []AIAgentTaskThreadRecord{{ThreadID: "thread", TaskID: "task", AgentID: "agent-a", AssignmentID: "assignment", WorkStatus: AgentWorkStatusRunning, AssignmentState: AgentAssignmentStateRunning, StartedAt: now}}
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	full, ok, err := f.store.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !ok {
		t.Fatal(err)
	}
	for _, kind := range []aiAgentReadProjection{agentReadProfiles, agentReadBootstrap, agentReadHistory, agentReadReconcile} {
		drainSnapshotRequests(f.requests)
		selected, ok, err := f.store.loadReadProjection(t.Context(), kind)
		if err != nil || !ok {
			t.Fatalf("projection %d: %t %v", kind, ok, err)
		}
		if !reflect.DeepEqual(full.Agents, selected.Agents) || !reflect.DeepEqual(full.TaskThreads, selected.TaskThreads) {
			t.Fatalf("projection %d changed source records", kind)
		}
		if len(f.requests) != 1 {
			t.Fatalf("projection %d did not use one transaction", kind)
		}
		req := <-f.requests
		var payload struct {
			TransactItems []struct {
				Get struct{ Key map[string]map[string]string }
			}
		}
		if err := json.Unmarshal(req.body, &payload); err != nil {
			t.Fatal(err)
		}
		if req.header.Get("X-Amz-Target") != dynamoDBSnapshotTransactGetTarget || len(payload.TransactItems) != 1+len(agentReadParts(kind)) {
			t.Fatal("projection read extra snapshot parts")
		}
	}
}

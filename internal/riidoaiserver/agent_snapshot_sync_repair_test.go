package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCommittedSyncRecoversTerminalJournalWithoutLocalFanout(t *testing.T) {
	fixture := newMembershipNativeScenario(t, "task-assignable-repair")
	assignment := createProviderMultiAssignment(t, fixture.handler, fixture.base, fixture.token, fixture.taskID, fixture.agentID)
	poll := pollAssignableRepairAssignment(t, t.Context(), fixture.store)
	if poll.Assignment.ID != assignment.AssignmentID {
		t.Fatal("polled different assignment")
	}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	state := &agentSnapshotSyncState{client: fixture.client, principal: principal}
	ctx := context.WithValue(t.Context(), agentSnapshotProjectionReaderKey{}, AssignmentProjectionReader(fixture.store))
	before, err := state.refresh(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Commit only to the durable journal, deliberately skip client projection/fanout.
	recordAssignableRepairCompleted(t, t.Context(), fixture.store, assignment.AssignmentID)
	after, err := state.refresh(ctx)
	if err != nil || after.Threads == before.Threads {
		t.Fatalf("missed terminal not recovered: %v", err)
	}
	history, err := fixture.client.ListAIAgentTaskThreadHistory(t.Context(), principal, fixture.taskID)
	if err != nil || len(history.Threads) == 0 || history.Threads[0].AssignmentState != AgentAssignmentStateCompleted {
		t.Fatalf("repaired history unavailable: %v", err)
	}
}

func TestCommittedSyncTerminalHintRefreshesBeforePeriodicTick(t *testing.T) {
	f := newMembershipNativeScenario(t, "task-assignable-repair")
	assignment := createProviderMultiAssignment(t, f.handler, f.base, f.token, f.taskID, f.agentID)
	pollAssignableRepairAssignment(t, t.Context(), f.store)
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	state := &agentSnapshotSyncState{client: f.client, principal: principal}
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), agentSnapshotProjectionReaderKey{}, AssignmentProjectionReader(f.store)))
	defer cancel()
	before, err := state.refresh(ctx)
	if err != nil {
		t.Fatal(err)
	}
	recordAssignableRepairCompleted(t, t.Context(), f.store, assignment.AssignmentID)
	hints := make(chan ClientStreamEvent, 1)
	hints <- ClientStreamEvent{EventType: AgentClientEventWorkStatusChanged}
	request := httptest.NewRequest(http.MethodGet, f.base+"/events?sync=1", nil)
	request.Header.Set(aiAgentTokenHeader, f.token)
	output := NewServer(f.config).committedSnapshotLive(ctx, request, state, hints, nil)
	select {
	case event := <-output:
		payload, ok := event.Payload.(agentSnapshotSyncEventData)
		if !ok || payload.Cursors.Threads == before.Threads {
			t.Fatal("terminal hint did not confirm committed change")
		}
	case <-time.After(time.Second):
		t.Fatal("terminal hint waited for periodic polling")
	}
}

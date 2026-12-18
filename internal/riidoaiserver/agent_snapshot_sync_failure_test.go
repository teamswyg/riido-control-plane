package riidoaiserver

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestCommittedSyncDoesNotAdvertiseFailedRepairAndRecoversOnRetry(t *testing.T) {
	f := newMembershipNativeScenario(t, "task-assignable-repair")
	assignment := createProviderMultiAssignment(t, f.handler, f.base, f.token, f.taskID, f.agentID)
	pollAssignableRepairAssignment(t, t.Context(), f.store)
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	state := &agentSnapshotSyncState{client: f.client, principal: principal}
	ctx := context.WithValue(t.Context(), agentSnapshotProjectionReaderKey{}, AssignmentProjectionReader(f.store))
	before, err := state.refresh(ctx)
	if err != nil {
		t.Fatal(err)
	}
	recordAssignableRepairCompleted(t, t.Context(), f.store, assignment.AssignmentID)
	native := f.client.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	original := native.httpClient
	transport := original.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	client := *original
	client.Transport = transferTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("X-Amz-Target") == dynamoDBTransactWriteTarget {
			return nil, errors.New("injected snapshot publication failure")
		}
		return transport.RoundTrip(req)
	})
	native.httpClient = &client
	if _, err := state.refresh(ctx); err == nil {
		t.Fatal("failed commit was acknowledged")
	}
	if state.view != nil {
		t.Fatal("speculative repaired view survived failure")
	}
	native.httpClient = original
	after, err := state.refresh(ctx)
	if err != nil || before.Threads == after.Threads {
		t.Fatalf("retry did not recover committed completion: %v", err)
	}
}

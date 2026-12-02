package riidoaiserver

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"
)

type externalJobTestAuthority struct{ allowed bool }

func (a externalJobTestAuthority) authorizeExternalJob(_ context.Context, j externalSessionJob) (string, error) {
	if !a.allowed {
		return "", ErrAuthorizationForbidden
	}
	return j.OwnerID, nil
}

type externalJobHistory struct {
	AIAgentClientStore
	thread AIAgentTaskThreadRecord
}

func (h externalJobHistory) ListAIAgentTaskThreadHistory(_ context.Context, _ AuthorizationResult, task string) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	return AIAgentTaskThreadHistoryCollectionResponse{TaskID: task, Threads: []AIAgentTaskThreadHistoryRecord{{TaskID: task, ThreadID: h.thread.ThreadID, AssignmentID: h.thread.AssignmentID}}}, nil
}

func newExternalSessionFixture(t *testing.T) (*DynamoDBAssignmentOperationStore, AuthorizationResult, AIAgentTaskThreadRecord, externalSessionLease) {
	t.Helper()
	now := time.Date(2026, 12, 2, 1, 0, 0, 0, time.UTC)
	record := sampleQueuedAssignmentOperationRecord(now)
	record.Assignment.State = AssignmentCompleted
	record.Assignment.ProviderSessionID = "native"
	record.Assignment.WorkspaceID = "workspace"
	record.Assignment.CreatedBy = "actor"
	projection, err := assignmentProjectionDynamoDBItem(record)
	if err != nil {
		t.Fatal(err)
	}
	fake := &assignmentContextFakeDynamoDB{items: map[string]sessionDynamoItem{}}
	fake.put(projection)
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	store := newAssignmentOperationStoreHarnessStore(t, dynamoDBAssignmentOperationStoreHarnessConfig{TableName: "test", AccessKeyID: "id", SessionToken: "token", Now: now}, server.URL)
	t.Cleanup(func() { store.Close() })
	store.enableExternalSessionFence = true
	p := AuthorizationResult{PrincipalID: "actor", WorkspaceID: "workspace"}
	th := AIAgentTaskThreadRecord{TaskID: record.TaskID, AgentID: record.AgentID, AssignmentID: record.AssignmentID, ThreadID: "thread"}
	link := externalSessionRequest{Operation: externalSessionLink, IdempotencyKey: "link"}
	lease, err := store.changeExternalSession(t.Context(), p, th, link)
	if err != nil {
		t.Fatal(err)
	}
	if duplicate, err := store.changeExternalSession(t.Context(), p, th, link); err != nil || duplicate != lease {
		t.Fatal("lost link receipt", err)
	}
	return store, p, th, lease
}

package riidoaiserver

import (
	"context"
	"errors"
	"testing"
)

type interruptedWorkerAuthority struct{ checks int }

func (a *interruptedWorkerAuthority) authorizeExternalJob(_ context.Context, job externalSessionJob) (string, error) {
	a.checks++
	if a.checks == 2 {
		return "", errSessionAuthorityUnavailable
	}
	return job.OwnerID, nil
}

func TestExternalSessionRestartFinishesApplyingJobOnce(t *testing.T) {
	store, p, th, lease := newExternalSessionFixture(t)
	summary := "saved before the worker restarted"
	input := externalSessionPush{SessionWriteTarget{WorkspaceID: p.WorkspaceID, TaskID: th.TaskID, ThreadID: th.ThreadID, LeaseID: lease.LeaseID, Action: "push", IdempotencyKey: "restart", ContentDigest: sha256Hex([]byte(summary))}, summary}
	job, err := store.queueExternalSummary(t.Context(), p, th, input)
	if err != nil {
		t.Fatal(err)
	}
	creds, err := store.credentialsProvider.Credentials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	history := externalJobHistory{thread: th}
	err = store.applyExternalSummary(t.Context(), creds, history, &interruptedWorkerAuthority{}, job.ID)
	if !errors.Is(err, errSessionAuthorityUnavailable) {
		t.Fatalf("expected transient interruption, got %v", err)
	}
	state, err := store.accessExternalJob(t.Context(), p.PrincipalID, job.ID, nil)
	if err != nil || state.State != "applying" {
		t.Fatalf("expected durable applying record, got %+v %v", state, err)
	}
	restarted := newAssignmentOperationStoreHarnessStore(t, dynamoDBAssignmentOperationStoreHarnessConfig{TableName: store.tableName, AccessKeyID: "id", SessionToken: "token", Now: store.now()}, store.endpoint)
	t.Cleanup(func() { restarted.Close() })
	for range 2 {
		if err := restarted.applyExternalSummary(t.Context(), creds, history, externalJobTestAuthority{true}, job.ID); err != nil {
			t.Fatal(err)
		}
	}
	base, err := history.ListAIAgentTaskThreadHistory(t.Context(), p, th.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	final, err := restarted.addExternalMessages(t.Context(), p.WorkspaceID, th.TaskID, base)
	if err != nil || len(final.Threads[0].Messages) != 1 || final.Threads[0].Messages[0].Body != summary {
		t.Fatalf("expected one durable message, got %+v err %v", final, err)
	}
}

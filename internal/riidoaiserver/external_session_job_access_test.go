package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestExternalJobOwnerCancellationAndDurableRead(t *testing.T) {
	now := time.Now().UTC()
	job := externalSessionJob{ID: externalSessionJobID("actor", "workspace", "task", "thread", "key"), WorkspaceID: "workspace", TaskID: "task", ThreadID: "thread", OwnerID: "actor", State: "queued", CreatedAt: now, ExpiresAt: now.Add(time.Hour), Revision: "initial", Summary: "private summary"}
	created, err := externalSessionJobPut("assignments", "", job)
	if err != nil {
		t.Fatal(err)
	}
	url, reset, mutations := jobDynamoFixture(t, job, created)
	cfg := dynamoDBAssignmentOperationStoreHarnessConfig{TableName: "assignments", Now: now, AccessKeyID: "AKID"}
	store := newAssignmentOperationStoreHarnessStore(t, cfg, url)
	defer store.Close()
	ctx := context.Background()
	target := SessionWriteTarget{WorkspaceID: "workspace", TaskID: "task", ThreadID: "thread", Action: "job-cancel", IdempotencyKey: job.ID}
	if _, err = store.accessExternalJob(ctx, "other", job.ID, nil); !errors.Is(err, errExternalJobMissing) {
		t.Fatalf("other principal %v", err)
	}
	other := target
	other.ThreadID = "other"
	if _, err = store.accessExternalJob(ctx, "actor", job.ID, &other); !errors.Is(err, errExternalJobMissing) {
		t.Fatalf("other thread %v", err)
	}
	result, err := store.accessExternalJob(ctx, "actor", job.ID, nil)
	payload, _ := json.Marshal(result)
	if err != nil || result.State != "queued" || strings.Contains(string(payload), "private") {
		t.Fatalf("public status %s, %v", payload, err)
	}

	reset(true)
	if _, err = store.accessExternalJob(ctx, "actor", job.ID, &target); !errors.Is(err, errExternalJobStarted) {
		t.Fatalf("worker already claimed %v", err)
	}
	reset(false)
	for range 2 {
		result, err = store.accessExternalJob(ctx, "actor", job.ID, &target)
		if err != nil || result.State != "canceled" {
			t.Fatalf("cancel %v %v", result, err)
		}
	}
	restarted := newAssignmentOperationStoreHarnessStore(t, cfg, url)
	defer restarted.Close()
	result, err = restarted.accessExternalJob(ctx, "actor", job.ID, nil)
	if err != nil || result.State != "canceled" || mutations() != 1 {
		t.Fatalf("durable result %v, mutations %d, err %v", result, mutations(), err)
	}
}

func TestExternalJobUnappliedSummaryOnlyForFork(t *testing.T) {
	job := externalSessionJob{State: "failed", Reason: "permission_revoked", Summary: "original summary"}
	if job.status().UnappliedSummary != "" {
		t.Fatal("unexpected summary after permission change")
	}
	job.Reason = "session_forked"
	if job.status().UnappliedSummary != job.Summary {
		t.Fatal("missing summary after session fork")
	}
}

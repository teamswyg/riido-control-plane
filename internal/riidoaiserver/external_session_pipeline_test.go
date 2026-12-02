package riidoaiserver

import (
	"errors"
	"strings"
	"testing"
)

func TestExternalSessionPushPersistsOneVisibleSummary(t *testing.T) {
	store, p, th, lease := newExternalSessionFixture(t)
	push := externalSessionPush{SessionWriteTarget{WorkspaceID: p.WorkspaceID, TaskID: th.TaskID, ThreadID: th.ThreadID, Action: "push", LeaseID: lease.LeaseID, IdempotencyKey: "sync", ContentDigest: sha256Hex([]byte("hello"))}, "hello"}
	job, err := store.queueExternalSummary(t.Context(), p, th, push)
	if err != nil || job.State != "queued" {
		t.Fatal(job, err)
	}
	other := push
	other.Summary = "different"
	other.ContentDigest = sha256Hex([]byte(other.Summary))
	if _, err := store.queueExternalSummary(t.Context(), p, th, other); !errors.Is(err, errExternalSessionRequestConflict) {
		t.Fatal("different content under same key", err)
	}
	creds, err := store.credentialsProvider.Credentials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	history := externalJobHistory{thread: th}
	if err := store.applyExternalSummary(t.Context(), creds, history, externalJobTestAuthority{true}, job.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.applyExternalSummary(t.Context(), creds, history, externalJobTestAuthority{true}, job.ID); err != nil {
		t.Fatal(err)
	}
	final, err := store.queueExternalSummary(t.Context(), p, th, push)
	if err != nil || final.State != "applied" || !strings.HasPrefix(final.ResultMessageID, "msg_") {
		t.Fatal(final, err)
	}
	base, _ := history.ListAIAgentTaskThreadHistory(t.Context(), p, th.TaskID)
	historyResult, err := store.addExternalMessages(t.Context(), p.WorkspaceID, th.TaskID, base)
	if err != nil {
		t.Fatal(err)
	}
	msgs := historyResult.Threads[0].Messages
	if len(msgs) != 1 || msgs[0].MessageID != final.ResultMessageID || msgs[0].AuthorPrincipalID != p.PrincipalID || msgs[0].Body != "hello" {
		t.Fatalf("saved messages %+v", msgs)
	}
	other.IdempotencyKey = "next"
	denied, err := store.queueExternalSummary(t.Context(), p, th, other)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.applyExternalSummary(t.Context(), creds, history, externalJobTestAuthority{}, denied.ID); err != nil {
		t.Fatal(err)
	}
	denied, err = store.accessExternalJob(t.Context(), p.PrincipalID, denied.ID, nil)
	if err != nil || denied.Reason != "permission_revoked" || denied.State != "failed" {
		t.Fatal(denied, err)
	}
	hidden := base
	hidden.Threads = []AIAgentTaskThreadHistoryRecord{{TaskID: th.TaskID, ThreadID: "other"}}
	out, err := store.addExternalMessages(t.Context(), p.WorkspaceID, th.TaskID, hidden)
	if err != nil || len(out.Threads[0].Messages) != 0 {
		t.Fatal("messages disclosed to another thread", err)
	}
}

package riidoaiserver

import "testing"

func TestExternalSessionJobRejectsReplacedThreadAssignment(t *testing.T) {
	store, principal, thread, lease := newExternalSessionFixture(t)
	summary := "queued before replacement"
	push := externalSessionPush{SessionWriteTarget{WorkspaceID: principal.WorkspaceID, TaskID: thread.TaskID, ThreadID: thread.ThreadID, Action: "push", LeaseID: lease.LeaseID, IdempotencyKey: "fork", ContentDigest: sha256Hex([]byte(summary))}, summary}
	job, err := store.queueExternalSummary(t.Context(), principal, thread, push)
	if err != nil {
		t.Fatal(err)
	}
	credentials, err := store.credentialsProvider.Credentials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	thread.AssignmentID = "replacement"
	err = store.applyExternalSummary(t.Context(), credentials, externalJobHistory{thread: thread}, externalJobTestAuthority{allowed: true}, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	final, err := store.accessExternalJob(t.Context(), principal.PrincipalID, job.ID, nil)
	if err != nil || final.State != "failed" || final.Reason != "session_forked" || final.ResultMessageID != "" {
		t.Fatalf("replaced target received queued summary: %+v, %v", final, err)
	}
}

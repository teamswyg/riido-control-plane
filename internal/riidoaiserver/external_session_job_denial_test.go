package riidoaiserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestExternalSessionJobRecordsAuthorityDenials(t *testing.T) {
	for _, reason := range []string{"logged_out", "target_deleted", "permission_revoked"} {
		for _, denyAt := range []int{1, 2} {
			t.Run(fmt.Sprintf("%s/check%d", reason, denyAt), func(t *testing.T) {
				store, p, thread, lease := newExternalSessionFixture(t)
				summary := "private test summary"
				target := SessionWriteTarget{WorkspaceID: p.WorkspaceID, TaskID: thread.TaskID, ThreadID: thread.ThreadID, LeaseID: lease.LeaseID, Action: "push", IdempotencyKey: "denial", ContentDigest: sha256Hex([]byte(summary))}
				job, err := store.queueExternalSummary(t.Context(), p, thread, externalSessionPush{target, summary})
				if err != nil {
					t.Fatal(err)
				}
				calls := 0
				api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					if calls < denyAt {
						_ = json.NewEncoder(w).Encode(map[string]any{"schema": "riido-cli-session-write.v1", "principal_id": p.PrincipalID, "resource": "cp", "operation_hash": target.digest(), "expires_at": time.Now().Add(30 * time.Second)})
						return
					}
					w.WriteHeader(http.StatusForbidden)
					code := reason
					if reason == "permission_revoked" {
						code = "access_denied"
					}
					_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
				}))
				t.Cleanup(api.Close)
				authority := &sessionTicketAuthority{origin: api.URL, resource: "cp", client: api.Client()}
				creds, err := store.credentialsProvider.Credentials(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				history := externalJobHistory{thread: thread}
				if err := store.applyExternalSummary(t.Context(), creds, history, authority, job.ID); err != nil {
					t.Fatal(err)
				}
				status, err := store.accessExternalJob(t.Context(), p.PrincipalID, job.ID, nil)
				if err != nil || status.State != "failed" || status.Reason != reason || status.ResultMessageID != "" || status.UnappliedSummary != "" {
					t.Fatalf("unexpected job status: %+v, %v", status, err)
				}
				if _, err := authority.AuthorizeSessionWrite(t.Context(), "unused", target); !errors.Is(err, ErrAuthorizationForbidden) {
					t.Fatalf("unexpected initial ticket error: %v", err)
				}
			})
		}
	}
}

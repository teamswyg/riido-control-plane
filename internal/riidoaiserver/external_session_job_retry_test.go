package riidoaiserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestExternalSessionJobRetriesInvalidAuthorityResponses(t *testing.T) {
	for _, tc := range []struct {
		name  string
		code  int
		body  string
		short bool
	}{
		{"ok unreadable", http.StatusOK, "{}", true},
		{"ok malformed", http.StatusOK, "{", false},
		{"ok invalid verdict", http.StatusOK, `{"schema":"not-a-verdict"}`, false},
		{"ok too large", http.StatusOK, strings.Repeat(" ", 4097), false},
		{"forbidden unreadable", http.StatusForbidden, `{"error":"access_denied"}`, true},
		{"forbidden html", http.StatusForbidden, "<html>Upstream error</html>", false},
		{"forbidden unknown code", http.StatusForbidden, `{"error":"other"}`, false},
		{"forbidden too large", http.StatusForbidden, strings.Repeat(" ", 4097), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, p, thread, lease := newExternalSessionFixture(t)
			summary := "summary after authority recovery"
			target := SessionWriteTarget{WorkspaceID: p.WorkspaceID, TaskID: thread.TaskID, ThreadID: thread.ThreadID, LeaseID: lease.LeaseID, Action: "push", IdempotencyKey: "retry", ContentDigest: sha256Hex([]byte(summary))}
			job, err := store.queueExternalSummary(t.Context(), p, thread, externalSessionPush{target, summary})
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				if calls == 2 {
					if tc.short {
						w.Header().Set("Content-Length", "4096")
					}
					w.WriteHeader(tc.code)
					_, _ = w.Write([]byte(tc.body))
					return
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"schema": "riido-cli-session-write.v1", "principal_id": p.PrincipalID, "resource": "cp", "operation_hash": target.digest(), "expires_at": time.Now().Add(30 * time.Second)})
			}))
			t.Cleanup(api.Close)
			authority := &sessionTicketAuthority{origin: api.URL, resource: "cp", client: api.Client()}
			creds, err := store.credentialsProvider.Credentials(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			history := externalJobHistory{thread: thread}
			apply := func() error { return store.applyExternalSummary(t.Context(), creds, history, authority, job.ID) }
			if err := apply(); !errors.Is(err, errSessionAuthorityUnavailable) {
				t.Fatalf("expected retry, got %v", err)
			}
			status, err := store.accessExternalJob(t.Context(), p.PrincipalID, job.ID, nil)
			if err != nil || status.State != "applying" || status.ResultMessageID != "" {
				t.Fatalf("unexpected interruption: %+v, %v", status, err)
			}
			for range 2 {
				if err := apply(); err != nil {
					t.Fatal(err)
				}
			}
			base, err := history.ListAIAgentTaskThreadHistory(t.Context(), p, thread.TaskID)
			if err != nil {
				t.Fatal(err)
			}
			result, err := store.addExternalMessages(t.Context(), p.WorkspaceID, thread.TaskID, base)
			if err != nil || len(result.Threads[0].Messages) != 1 || result.Threads[0].Messages[0].Body != summary {
				t.Fatalf("expected one recovered summary, got %+v, %v", result, err)
			}
		})
	}
}

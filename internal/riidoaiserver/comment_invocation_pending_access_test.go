package riidoaiserver

import (
	"strconv"
	"testing"
)

func TestPendingCommentHandoffRevalidatesAccessAndRetainsDependencyFailures(t *testing.T) {
	for _, status := range []int{403, 503} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			f := pendingBusyCommentFixture(t)
			finishBusyCommentTarget(t, f)
			f.status = status
			_, err := f.s.retryPendingCommentInvocations(t.Context(), "")
			if (err != nil) != (status == 503) {
				t.Fatalf("retry status %d: %v", status, err)
			}
			if len(f.threads(t)) != 2 {
				t.Fatal("published without fresh authorization")
			}
			events, _, err := f.client.listPendingCommentInvocations(t.Context(), "", 32)
			if err != nil || (len(events) > 0) != (status == 503) {
				t.Fatalf("pending after %d: %d %v", status, len(events), err)
			}
			if status == 503 {
				f.status = 200
				if _, err := f.s.retryPendingCommentInvocations(t.Context(), ""); err != nil {
					t.Fatal(err)
				}
				if len(f.threads(t)) != 3 {
					t.Fatal("lost handoff after dependency recovery")
				}
			}
		})
	}
}

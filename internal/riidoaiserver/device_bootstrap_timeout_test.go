package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestBootstrapDeadlineIsolation(t *testing.T) {
	for _, tc := range []struct {
		name            string
		limit, expected time.Duration
	}{
		{"ordinary", 0, 2 * time.Second}, {"issue", bootstrapIssueLimit, 3500 * time.Millisecond}, {"operation", bootstrapOperationLimit, 8 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, short := range []bool{false, true} {
				w := httptest.NewRecorder()
				r := httptest.NewRequest(http.MethodPost, "/", nil)
				start := time.Now()
				expected := tc.expected
				if short {
					expected = time.Second
					ctx, cancel := context.WithDeadline(r.Context(), start.Add(expected))
					defer cancel()
					r = r.WithContext(ctx)
				}
				invoked := false
				run := func(q *http.Request) (any, error) {
					invoked = true
					d, ok := q.Context().Deadline()
					if !ok || d.Before(start.Add(expected)) || d.After(time.Now().Add(expected)) {
						t.Fatal("wrong deadline")
					}
					return struct{}{}, nil
				}
				if tc.limit == 0 {
					installationHTTP(w, r, run)
				} else {
					installationHTTPWithTimeout(w, r, tc.limit, run)
				}
				if !invoked || w.Code != http.StatusOK {
					t.Fatalf("handler status %d", w.Code)
				}
			}
		})
	}
}

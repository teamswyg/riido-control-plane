package riidoaiserver

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAgentReadCancellationRequiresCallerCancellation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cancel bool
		err    error
		want   int
	}{
		{"caller", true, fmt.Errorf("private: %w", context.Canceled), 408},
		{"dependency", false, context.Canceled, 503},
		{"deadline", false, context.DeadlineExceeded, 503},
		{"outage", true, errors.New("private"), 503},
		{"forbidden", true, ErrAuthorizationForbidden, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, scope := range []bool{false, true} {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				if tc.cancel {
					cancel()
				}
				r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v2/client/workspaces/test/ai-agent/runs/run/reads", nil)
				r.Header.Set("Authorization", "Bearer viewer-token")
				r.Header.Set(aiAgentTokenHeader, "private")
				w := httptest.NewRecorder()
				s, reader, _ := runReadsTestServer(t, nil)
				var ok bool
				if scope {
					reader.err = tc.err
					_, ok = s.currentRunReadSources(w, r, "test", "task", "")
				} else {
					s.config.Authorizer = canaryFailureAuthorizer{err: tc.err}
					_, ok = s.authorizeRequest(w, r, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionRead})
				}
				if ok || w.Code != tc.want || strings.Contains(w.Body.String(), "private") {
					t.Errorf("scope=%t allowed=%t status=%d want %d", scope, ok, w.Code, tc.want)
				}
			}
		})
	}
}

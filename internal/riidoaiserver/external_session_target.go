package riidoaiserver

import (
	"context"
	"net/http"
	"strings"
)

const (
	externalSessionTicketPrefix = "riido_cli_session_v1_"
	externalSessionPath         = "/v1/cli/session-leases"
	externalPushPath            = "/v1/cli/session-push"
)

type SessionWriteTarget struct {
	ContentDigest  string `json:"content_digest,omitempty"`
	WorkspaceID    string `json:"workspace_id"`
	TaskID         string `json:"task_id"`
	ThreadID       string `json:"thread_id"`
	Action         string `json:"action"`
	IdempotencyKey string `json:"idempotency_key"`
	LeaseID        string `json:"lease_id"`
}

func (t SessionWriteTarget) request() externalSessionRequest {
	return externalSessionRequest{externalSessionOperation(t.Action), t.IdempotencyKey, t.LeaseID}
}

func (t SessionWriteTarget) digest() string {
	parts := []string{t.WorkspaceID, t.TaskID, t.ThreadID, t.Action, t.IdempotencyKey, t.LeaseID}
	if t.ContentDigest != "" {
		parts = append(parts, t.ContentDigest)
	}
	return externalSessionDigest(parts...)
}

type SessionWriteAuthorizer interface {
	AuthorizeSessionWrite(context.Context, string, SessionWriteTarget) (string, error)
}

func hasExternalSessionCredential(r *http.Request) bool {
	for _, h := range []string{"Authorization", aiAgentTokenHeader} {
		for _, v := range r.Header.Values(h) {
			if strings.Contains(v, externalSessionTicketPrefix) {
				return true
			}
		}
	}
	return false
}

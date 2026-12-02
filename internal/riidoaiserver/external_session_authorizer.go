package riidoaiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

var errSessionAuthorityUnavailable = errors.New("session write authorization unavailable")

type sessionTicketAuthority struct {
	origin, resource, credential string
	client                       *http.Client
}

func (*sessionTicketAuthority) String() string   { return "sessionTicketAuthority[redacted]" }
func (*sessionTicketAuthority) GoString() string { return "sessionTicketAuthority[redacted]" }
func NewSessionWriteAuthorizer(origin, resource, credential string) (SessionWriteAuthorizer, error) {
	if !cliInstallationResource(origin) || !cliInstallationResource(resource) || origin == resource || len(credential) < 32 || len(credential) > 512 {
		return nil, errSessionAuthorityUnavailable
	}
	for _, c := range credential {
		if c < 33 || c > 126 {
			return nil, errSessionAuthorityUnavailable
		}
	}
	return &sessionTicketAuthority{origin, resource, credential, &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func (a *sessionTicketAuthority) AuthorizeSessionWrite(ctx context.Context, token string, t SessionWriteTarget) (string, error) {
	body, err := json.Marshal(struct {
		SessionWriteTarget
		Ticket   string `json:"ticket"`
		Resource string `json:"resource"`
	}{t, token, a.resource})
	if err != nil {
		return "", errSessionAuthorityUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.origin+"/internal/cli/session-write/authorize", bytes.NewReader(body))
	if err != nil {
		return "", errSessionAuthorityUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+a.credential)
	req.Header.Set("Content-Type", "application/json")
	res, err := a.client.Do(req)
	if err != nil {
		return "", errSessionAuthorityUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == 403 {
		return "", ErrAuthorizationForbidden
	}
	if res.StatusCode != 200 {
		return "", errSessionAuthorityUnavailable
	}
	payload, err := io.ReadAll(io.LimitReader(res.Body, (4<<10)+1))
	var verdict struct {
		Schema    string    `json:"schema"`
		Resource  string    `json:"resource"`
		Principal string    `json:"principal_id"`
		Digest    string    `json:"operation_hash"`
		Expires   time.Time `json:"expires_at"`
	}
	if err != nil || len(payload) > 4<<10 || json.Unmarshal(payload, &verdict) != nil || verdict.Schema != "riido-cli-session-write.v1" || verdict.Resource != a.resource || verdict.Digest != t.digest() || !cliInstallationID(verdict.Principal) || !verdict.Expires.After(time.Now()) || verdict.Expires.After(time.Now().Add(time.Minute)) {
		return "", ErrAuthorizationForbidden
	}
	return verdict.Principal, nil
}

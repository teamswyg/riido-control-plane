package riidoaiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func (a *sessionTicketAuthority) AuthorizeSessionWrite(ctx context.Context, token string, t SessionWriteTarget) (string, error) {
	return a.checkSessionAuthority(ctx, token, t, "/internal/cli/session-write/authorize")
}

func (a *sessionTicketAuthority) authorizeExternalJob(ctx context.Context, j externalSessionJob) (string, error) {
	return a.checkSessionAuthority(ctx, j.ID, j.target(), externalJobAuthorityPath)
}

func (a *sessionTicketAuthority) checkSessionAuthority(ctx context.Context, token string, t SessionWriteTarget, path string) (string, error) {
	digest := t.ContentDigest
	wireTarget := t
	wireTarget.ContentDigest = ""
	body, err := json.Marshal(struct {
		SessionWriteTarget
		Ticket   string `json:"ticket"`
		Resource string `json:"resource"`
	}{wireTarget, token, a.resource})
	if err != nil {
		return "", errSessionAuthorityUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.origin+path, bytes.NewReader(body))
	if err != nil {
		return "", errSessionAuthorityUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+a.credential)
	req.Header.Set("Content-Type", "application/json")
	if digest != "" {
		req.Header.Set("X-Riido-Content-Sha256", digest)
	}
	res, err := a.client.Do(req)
	if err != nil {
		return "", errSessionAuthorityUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusForbidden {
		return "", sessionAuthorityDenial(path, res.Body)
	}
	if res.StatusCode != http.StatusOK {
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
		return "", errSessionAuthorityUnavailable
	}
	return verdict.Principal, nil
}

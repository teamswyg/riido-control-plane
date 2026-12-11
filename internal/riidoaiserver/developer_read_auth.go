package riidoaiserver

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	developerReadTokenPrefix = "riido_developer_read_v1_"
	developerReadSchema      = "riido-developer-reads.v1"
)

// DeveloperReadVerifier accepts only request-bound assertions from the monolith.
// Original user OAuth credentials and Workspace API keys never reach this port.
type DeveloperReadVerifier struct {
	issuer, resource, key string
	now                   func() time.Time
}

func (*DeveloperReadVerifier) String() string               { return "DeveloperReadVerifier[redacted]" }
func (*DeveloperReadVerifier) GoString() string             { return "DeveloperReadVerifier[redacted]" }
func (*DeveloperReadVerifier) MarshalJSON() ([]byte, error) { return []byte(`"redacted"`), nil }

func NewDeveloperReadVerifier(issuer, resource, key string) (*DeveloperReadVerifier, error) {
	if !developerReadOrigin(issuer) || !developerReadOrigin(resource) || issuer == resource || len(key) < 32 || len(key) > 512 {
		return nil, errors.New("invalid developer read configuration")
	}
	for _, r := range key {
		if r < 33 || r > 126 {
			return nil, errors.New("invalid developer read configuration")
		}
	}
	return &DeveloperReadVerifier{issuer: issuer, resource: resource, key: key, now: time.Now}, nil
}

func developerReadOrigin(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")) &&
		u.Host != "" && u.User == nil && u.Path == "" && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && raw == u.Scheme+"://"+u.Host
}

func hasDeveloperReadCredential(r *http.Request) bool {
	for _, header := range []string{"Authorization", aiAgentTokenHeader} {
		for _, value := range r.Header.Values(header) {
			if strings.Contains(value, developerReadTokenPrefix) {
				return true
			}
		}
	}
	return false
}

package riidoaiserver

import (
	"errors"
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

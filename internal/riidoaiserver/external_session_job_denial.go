package riidoaiserver

import (
	"encoding/json"
	"errors"
	"io"
)

const externalJobAuthorityPath = "/internal/cli/session-job/authorize"

var (
	errExternalJobLoggedOut     = errors.New("external job login revoked")
	errExternalJobTargetDeleted = errors.New("external job target deleted")
)

// Only deferred jobs publish these two stable, known denial reasons.
func sessionAuthorityDenial(path string, body io.Reader) error {
	if path == externalJobAuthorityPath {
		raw, err := io.ReadAll(io.LimitReader(body, (4<<10)+1))
		var denial struct {
			Code string `json:"error"`
		}
		if err == nil && len(raw) <= 4<<10 && json.Unmarshal(raw, &denial) == nil {
			switch denial.Code {
			case "logged_out":
				return errExternalJobLoggedOut
			case "target_deleted":
				return errExternalJobTargetDeleted
			}
		}
	}
	return ErrAuthorizationForbidden
}

func jobAuthorityFailure(actor, owner string, err error) string {
	switch {
	case errors.Is(err, errExternalJobLoggedOut):
		return "logged_out"
	case errors.Is(err, errExternalJobTargetDeleted):
		return "target_deleted"
	case errors.Is(err, ErrAuthorizationForbidden), err == nil && actor != owner:
		return "permission_revoked"
	default:
		return ""
	}
}

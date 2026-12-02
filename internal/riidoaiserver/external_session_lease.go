package riidoaiserver

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

const externalSessionLeaseDuration = 10 * time.Minute

var (
	errExternalSessionBusy            = errors.New("native session is in use; release it or start a different session")
	errExternalSessionLost            = errors.New("external session lease is no longer active")
	errExternalSessionRequestConflict = errors.New("idempotency key already used for a different external session request")
)

type externalSessionOperation string

const (
	externalSessionLink      externalSessionOperation = "link"
	externalSessionHeartbeat externalSessionOperation = "heartbeat"
	externalSessionRelease   externalSessionOperation = "release"
)

// The caller supplies the principal and thread from current task-write authorization.
// Native session IDs are derived exclusively from the server's assignment projection.
type externalSessionRequest struct {
	Operation      externalSessionOperation
	IdempotencyKey string
	LeaseID        string
}

type externalSessionLease struct {
	LeaseID   string    `json:"lease_id"`
	State     string    `json:"state"`
	ExpiresAt time.Time `json:"expires_at"`
}

// No TTL on the ownership row. Expiry cannot prove that the external process
// stopped using the provider session. Only release authorizes another resume.
type externalSessionOwner struct {
	Revision           string               `json:"revision"`
	NativeAssignmentID string               `json:"native_assignment_id,omitempty"`
	Binding            string               `json:"binding,omitempty"`
	Lease              externalSessionLease `json:"lease,omitempty"`
}

func externalSessionDigest(parts ...string) string {
	value, _ := json.Marshal(parts)
	return sha256Hex(value)
}

func externalSessionNonce() string {
	var value [32]byte
	rand.Read(value[:])
	return hex.EncodeToString(value[:])
}

func (current externalSessionOwner) transition(req externalSessionRequest, binding string, now time.Time) (externalSessionOwner, error) {
	next := current
	switch req.Operation {
	case externalSessionLink:
		if req.LeaseID != "" {
			return current, ErrAuthorizationForbidden
		}
		if current.Lease.State == "active" {
			return current, errExternalSessionBusy
		}
		next = externalSessionOwner{Binding: binding, Lease: externalSessionLease{LeaseID: externalSessionNonce(), State: "active", ExpiresAt: now.Add(externalSessionLeaseDuration)}}
	case externalSessionHeartbeat, externalSessionRelease:
		if current.Binding != binding || req.LeaseID == "" || current.Lease.LeaseID != req.LeaseID || current.Lease.State != "active" {
			return current, errExternalSessionLost
		}
		if req.Operation == externalSessionRelease {
			next.Lease.State = "released"
		} else {
			if !now.Before(current.Lease.ExpiresAt) {
				return current, errExternalSessionLost
			}
			next.Lease.ExpiresAt = now.Add(externalSessionLeaseDuration)
		}
	default:
		return current, ErrAuthorizationForbidden
	}
	next.Revision = externalSessionNonce()
	return next, nil
}

func (req externalSessionRequest) valid() bool {
	if len(req.IdempotencyKey) == 0 || len(req.IdempotencyKey) > 128 {
		return false
	}
	for _, c := range req.IdempotencyKey {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	switch req.Operation {
	case externalSessionLink:
		return req.LeaseID == ""
	case externalSessionHeartbeat, externalSessionRelease:
		_, err := hex.DecodeString(req.LeaseID)
		return len(req.LeaseID) == 64 && err == nil
	}
	return false
}

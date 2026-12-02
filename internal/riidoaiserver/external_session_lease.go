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
	value, err := json.Marshal(parts)
	if err != nil {
		panic(err)
	}
	return sha256Hex(value)
}

func externalSessionNonce() string {
	var value [32]byte
	rand.Read(value[:])
	return hex.EncodeToString(value[:])
}

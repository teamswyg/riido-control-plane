package riidoaiserver

import (
	"encoding/hex"
	"time"
)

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
		valid := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.'
		if !valid {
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

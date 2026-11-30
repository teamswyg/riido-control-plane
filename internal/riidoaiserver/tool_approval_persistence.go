package riidoaiserver

import (
	"context"
	"errors"
)

// A nil expected record means create-if-absent. The assignment projection is
// checked in the same transaction so a concurrent cancellation wins safely.
type toolApprovalPersistence interface {
	LoadToolApproval(context.Context, string, string, string) (storedToolApproval, bool, error)
	ListStoredToolApprovals(context.Context, string) ([]storedToolApproval, error)
	SaveToolApproval(context.Context, storedToolApproval, *storedToolApproval, AssignmentProjection) error
}

type storedToolApproval struct {
	Request  ToolApprovalRequest   `json:"request"`
	Decision *ToolApprovalDecision `json:"decision,omitempty"`
}

var errToolApprovalConflict = errors.New("tool approval changed concurrently; retry the request")

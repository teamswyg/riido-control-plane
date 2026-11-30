package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

func TestDurableToolApprovalExpiredRequestCannotBeApproved(t *testing.T) {
	ops := newDurableApprovalTestOperations(t)
	a := ops.projection.Assignment
	clock := &toolApprovalTestClock{now: a.CreatedAt}
	first := NewStoreWithConfig(StoreConfig{OperationStore: ops, Now: clock.Now})
	second := NewStoreWithConfig(StoreConfig{OperationStore: ops, Now: clock.Now})
	defer first.Close()
	defer second.Close()
	ctx := context.Background()
	approval := mustCreateStoreToolApproval(t, first, ctx, ToolApprovalRequest{
		ApprovalID: "expired", AssignmentID: a.ID, TaskID: a.TaskID, AgentID: a.AgentID,
		ToolID: "write", RequestedAt: clock.Now(), ExpiresAt: clock.Now().Add(time.Minute),
	})
	clock.Set(clock.Now().Add(2 * time.Minute))
	result, decision, err := second.DecideToolApproval(ctx, a.TaskID, ToolApprovalDecision{
		AssignmentID: a.ID, ApprovalID: approval.ApprovalID, Decision: ApprovalDecisionApprove, DecidedBy: "human",
	})
	if err != nil || result.Status != ApprovalTimedOut || decision != nil {
		t.Fatalf("expired decision: %+v %v", result, err)
	}
	result, _, err = first.WaitForToolApproval(ctx, a.AgentID, a.ID, approval.ApprovalID, 0, 0)
	if err != nil || result.Status != ApprovalTimedOut {
		t.Fatalf("expired state not durable: %+v %v", result, err)
	}
}

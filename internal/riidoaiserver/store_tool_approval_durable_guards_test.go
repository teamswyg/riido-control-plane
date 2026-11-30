package riidoaiserver

import (
	"context"
	"errors"
	"testing"
)

func TestDurableToolApprovalRejectsCancellationRaceAndWrongCaller(t *testing.T) {
	ops := newDurableApprovalTestOperations(t)
	store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	defer store.Close()
	a := ops.projection.Assignment
	ctx := context.Background()
	if _, err := store.CreateToolApproval(ctx, "another-agent", ToolApprovalRequest{
		ApprovalID: "spoofed", AssignmentID: a.ID, TaskID: a.TaskID, AgentID: a.AgentID, ToolID: "write",
	}); err == nil {
		t.Fatal("another agent created approval using the assignment owner's body identity")
	}
	approval := mustCreateStoreToolApproval(t, store, ctx, ToolApprovalRequest{
		ApprovalID: "guard", AssignmentID: a.ID, TaskID: a.TaskID, AgentID: a.AgentID, ToolID: "write",
	})
	if _, _, err := store.WaitForToolApproval(ctx, "another-agent", a.ID, approval.ApprovalID, 0, 0); err == nil {
		t.Fatal("another agent read approval")
	}
	decision := ToolApprovalDecision{AssignmentID: a.ID, ApprovalID: approval.ApprovalID, Decision: ApprovalDecisionApprove, DecidedBy: "human"}
	if _, _, err := store.DecideToolApproval(ctx, "another-task", decision); err == nil {
		t.Fatal("another task decided approval")
	}
	ops.cancelOnSave = true
	if _, _, err := store.DecideToolApproval(ctx, a.TaskID, decision); err == nil {
		t.Fatal("approval won concurrent cancellation")
	}
	record, _, _ := ops.LoadToolApproval(ctx, a.TaskID, a.ID, approval.ApprovalID)
	if record.Request.Status != ApprovalPending || record.Decision != nil {
		t.Fatal("cancelled assignment acquired permission")
	}
}

func TestDurableToolApprovalStorageErrorDoesNotUseLocalCache(t *testing.T) {
	ops := newDurableApprovalTestOperations(t)
	store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	defer store.Close()
	a := ops.projection.Assignment
	ctx := context.Background()
	approval := mustCreateStoreToolApproval(t, store, ctx, ToolApprovalRequest{
		ApprovalID: "storage", AssignmentID: a.ID, TaskID: a.TaskID, AgentID: a.AgentID, ToolID: "write",
	})
	ops.approvalErr = errors.New("storage unavailable")
	if _, _, err := store.WaitForToolApproval(ctx, a.AgentID, a.ID, approval.ApprovalID, 0, 0); !errors.Is(err, ops.approvalErr) {
		t.Fatalf("wait concealed storage failure: %v", err)
	}
	if _, err := store.ListTaskToolApprovals(ctx, a.TaskID); !errors.Is(err, ops.approvalErr) {
		t.Fatalf("list concealed storage failure: %v", err)
	}
	if _, _, err := store.DecideToolApproval(ctx, a.TaskID, ToolApprovalDecision{
		AssignmentID: a.ID, ApprovalID: approval.ApprovalID, Decision: ApprovalDecisionApprove, DecidedBy: "human",
	}); !errors.Is(err, ops.approvalErr) {
		t.Fatalf("decision concealed storage failure: %v", err)
	}
}

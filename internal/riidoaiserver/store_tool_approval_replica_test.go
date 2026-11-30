package riidoaiserver

import (
	"context"
	"testing"
)

func TestToolApprovalSurvivesReplicaChange(t *testing.T) {
	ctx := context.Background()
	ops := newDurableApprovalTestOperations(t)
	a := ops.projection.Assignment
	newReplica := func() *Store {
		store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
		t.Cleanup(func() { store.Close() })
		return store
	}
	first, second := newReplica(), newReplica()
	approval := mustCreateStoreToolApproval(t, first, ctx, ToolApprovalRequest{
		ApprovalID: "approval-1", AssignmentID: a.ID, TaskID: a.TaskID,
		AgentID: a.AgentID, ToolID: "body-write", ToolName: "riido.update_document_body",
	})
	result, _, err := second.WaitForToolApproval(ctx, a.AgentID, a.ID, approval.ApprovalID, 0, 0)
	if err != nil || result.Status != ApprovalPending {
		t.Fatalf("another replica lost pending approval: status=%s err=%v", result.Status, err)
	}
	mustDecideStoreToolApproval(t, second, ctx, a.TaskID, approval, ApprovalDecisionApprove)
	result, decision, err := newReplica().WaitForToolApproval(ctx, a.AgentID, a.ID, approval.ApprovalID, 0, 0)
	if err != nil || result.Status != ApprovalApproved || decision == nil {
		t.Fatalf("restart lost explicit decision: status=%s decision=%v err=%v", result.Status, decision, err)
	}
}

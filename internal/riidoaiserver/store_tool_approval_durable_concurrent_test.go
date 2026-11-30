package riidoaiserver

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestDurableToolApprovalConcurrentFirstDecisionWins(t *testing.T) {
	ops := newDurableApprovalTestOperations(t)
	first := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	second := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	defer first.Close()
	defer second.Close()
	a := ops.projection.Assignment
	ctx := context.Background()
	approval := mustCreateStoreToolApproval(t, first, ctx, ToolApprovalRequest{
		ApprovalID: "concurrent", AssignmentID: a.ID, TaskID: a.TaskID, AgentID: a.AgentID, ToolID: "write",
	})
	var wg sync.WaitGroup
	results := make(chan ToolApprovalResult, 2)
	for i, store := range []*Store{first, second} {
		wg.Go(func() {
			decision := ApprovalDecisionApprove
			if i == 1 {
				decision = ApprovalDecisionDeny
			}
			result, _, err := store.DecideToolApproval(ctx, a.TaskID, ToolApprovalDecision{
				AssignmentID: a.ID, ApprovalID: approval.ApprovalID, Decision: decision, DecidedBy: "human",
			})
			if err != nil {
				t.Errorf("decide: %v", err)
			}
			results <- result
		})
	}
	wg.Wait()
	if a, b := <-results, <-results; a.Status != b.Status || (a.Status != ApprovalApproved && a.Status != ApprovalDenied) {
		t.Fatalf("replicas returned different decisions: %s %s", a.Status, b.Status)
	}
}

func TestDurableToolApprovalLongPollSeesOtherReplicaDecision(t *testing.T) {
	ops := newDurableApprovalTestOperations(t)
	first := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	second := NewStoreWithConfig(StoreConfig{OperationStore: ops})
	defer first.Close()
	defer second.Close()
	a := ops.projection.Assignment
	ctx := context.Background()
	approval := mustCreateStoreToolApproval(t, first, ctx, ToolApprovalRequest{
		ApprovalID: "long-poll", AssignmentID: a.ID, TaskID: a.TaskID, AgentID: a.AgentID, ToolID: "write",
	})
	finished := make(chan ToolApprovalResult, 1)
	go func() {
		result, _, err := first.WaitForToolApproval(ctx, a.AgentID, a.ID, approval.ApprovalID, 100*time.Millisecond, time.Second)
		if err != nil {
			t.Errorf("wait: %v", err)
		}
		finished <- result
	}()
	mustDecideStoreToolApproval(t, second, ctx, a.TaskID, approval, ApprovalDecisionApprove)
	if result := <-finished; result.Status != ApprovalApproved {
		t.Fatalf("long poll returned stale status: %s", result.Status)
	}
}

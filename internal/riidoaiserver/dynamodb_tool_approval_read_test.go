package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestDynamoDBToolApprovalReadsAreConsistentAndTaskScoped(t *testing.T) {
	ops := newDurableApprovalTestOperations(t)
	a := ops.projection.Assignment
	record := storedToolApproval{Request: ToolApprovalRequest{
		ApprovalID: "approval", AssignmentID: a.ID, TaskID: a.TaskID, AgentID: a.AgentID,
		ToolID: "write", Status: ApprovalPending, RequestedAt: a.CreatedAt,
	}}
	encoded, _ := json.Marshal(record)
	item := toolApprovalDynamoKey(a.TaskID, a.ID, record.Request.ApprovalID)
	item["payload"] = map[string]string{"S": string(encoded)}
	pages := 0
	store, requests := newDynamoDBAssignmentOperationStoreHarness(t, dynamoDBAssignmentOperationStoreHarnessConfig{
		RequestBuffer: 5,
		Handler: func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Amz-Target") == dynamoDBGetItemTarget {
				_ = json.NewEncoder(w).Encode(map[string]any{"Item": item})
				return
			}
			pages++
			if pages == 1 {
				_ = json.NewEncoder(w).Encode(map[string]any{"Items": []any{item}, "LastEvaluatedKey": toolApprovalDynamoKey(a.TaskID, a.ID, record.Request.ApprovalID)})
			} else {
				_ = json.NewEncoder(w).Encode(map[string]any{"Items": []any{}})
			}
		},
	})
	got, found, err := store.LoadToolApproval(context.Background(), a.TaskID, a.ID, record.Request.ApprovalID)
	if err != nil || !found || got.Request.Status != ApprovalPending {
		t.Fatalf("get found=%v err=%v", found, err)
	}
	listed, err := store.ListStoredToolApprovals(context.Background(), a.TaskID)
	if err != nil || len(listed) != 1 || pages != 2 {
		t.Fatalf("pagination records=%d pages=%d err=%v", len(listed), pages, err)
	}
	for range 3 {
		var req struct {
			ConsistentRead            bool
			ExpressionAttributeValues map[string]map[string]string
			Key                       map[string]map[string]string
		}
		if err := json.Unmarshal((<-requests).body, &req); err != nil {
			t.Fatal(err)
		}
		if !req.ConsistentRead {
			t.Fatal("read may return stale permission")
		}
		if req.Key == nil && req.ExpressionAttributeValues[":pk"]["S"] != "TOOL_APPROVAL#"+a.TaskID {
			t.Fatal("list escaped task partition")
		}
	}
	if _, _, err := store.LoadToolApproval(context.Background(), "another-task", a.ID, record.Request.ApprovalID); err == nil {
		t.Fatal("accepted another task's record")
	}
}

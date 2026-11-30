package riidoaiserver

import (
	"context"
	"encoding/json"
	"testing"
)

func TestDynamoDBToolApprovalWriteFencesDecisionAndAssignment(t *testing.T) {
	store, requests := newDynamoDBAssignmentOperationStoreHarness(t, dynamoDBAssignmentOperationStoreHarnessConfig{RequestBuffer: 3})
	ops := newDurableApprovalTestOperations(t)
	a := ops.projection.Assignment
	record := storedToolApproval{Request: ToolApprovalRequest{
		ApprovalID: "approval", AssignmentID: a.ID, TaskID: a.TaskID, AgentID: a.AgentID,
		ToolID: "write", Status: ApprovalPending, RequestedAt: a.CreatedAt,
	}}
	if err := store.SaveToolApproval(context.Background(), record, nil, ops.projection); err != nil {
		t.Fatal(err)
	}
	first := <-requests
	if first.header.Get("X-Amz-Target") != dynamoDBTransactWriteTarget {
		t.Fatal("write was not atomic")
	}
	var req struct{ TransactItems []dynamoDBTransactWriteItem }
	if err := json.Unmarshal(first.body, &req); err != nil {
		t.Fatal(err)
	}
	if len(req.TransactItems) != 2 || req.TransactItems[0].Put.ConditionExpression != "attribute_not_exists(pk)" {
		t.Fatal("create can overwrite an existing approval")
	}
	check := req.TransactItems[1].ConditionCheck
	if check == nil || check.ExpressionAttributeValues[":seq"]["N"] != "10" || check.ExpressionAttributeValues[":state"]["S"] != string(AssignmentRunning) {
		t.Fatal("assignment state and revision were not fenced")
	}
	if _, exists := req.TransactItems[0].Put.Item["agent_id"]; exists {
		t.Fatal("approval polluted agent queue GSI")
	}
	previous := record
	record.Request.Status = ApprovalApproved
	record.Decision = &ToolApprovalDecision{ApprovalID: record.Request.ApprovalID, AssignmentID: a.ID, Decision: ApprovalDecisionApprove, DecidedBy: "human", DecidedAt: a.CreatedAt}
	if err := store.SaveToolApproval(context.Background(), record, &previous, ops.projection); err != nil {
		t.Fatal(err)
	}
	second := <-requests
	if err := json.Unmarshal(second.body, &req); err != nil {
		t.Fatal(err)
	}
	put := req.TransactItems[0].Put
	if put.ConditionExpression != "payload = :expected" || put.ExpressionAttributeValues[":expected"]["S"] == "" {
		t.Fatal("decision did not conditionally replace the original request")
	}
}

package riidoaiserver

import "context"

type createToolApprovalCmd struct {
	ctx     context.Context
	agentID string
	req     ToolApprovalRequest
	reply   chan toolApprovalCreateResult
}

type toolApprovalCreateResult struct {
	approval ToolApprovalRequest
	err      error
}

type listToolApprovalsCmd struct {
	ctx    context.Context
	taskID string
	reply  chan toolApprovalListResult
}

type toolApprovalListResult struct {
	approvals []ToolApprovalRequest
	err       error
}

type decideToolApprovalCmd struct {
	ctx      context.Context
	taskID   string
	decision ToolApprovalDecision
	reply    chan toolApprovalDecisionResult
}

type readToolApprovalCmd struct {
	ctx          context.Context
	agentID      string
	assignmentID string
	approvalID   string
	reply        chan toolApprovalDecisionResult
}

type toolApprovalDecisionResult struct {
	approval ToolApprovalRequest
	result   ToolApprovalResult
	decision *ToolApprovalDecision
	mutated  bool
	err      error
}

type registerToolApprovalWaiterCmd struct {
	key   string
	reply chan registerToolApprovalWaiterResult
}

type registerToolApprovalWaiterResult struct {
	ch chan struct{}
	id int64
}

type unregisterToolApprovalWaiterCmd struct {
	key   string
	id    int64
	reply chan struct{}
}

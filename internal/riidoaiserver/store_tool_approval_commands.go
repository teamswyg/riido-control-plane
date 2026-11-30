package riidoaiserver

func (s *Store) createToolApprovalCommand(state *storeState, msg createToolApprovalCmd) toolApprovalCreateResult {
	if _, durable := s.operationStore.(toolApprovalPersistence); durable {
		approval, err := s.createDurableToolApproval(msg.ctx, state, msg.agentID, msg.req)
		return toolApprovalCreateResult{approval: approval, err: err}
	}
	approval, err := s.handleCreateToolApproval(state, msg.agentID, msg.req)
	if err == nil {
		err = s.saveSnapshot(state)
	}
	return toolApprovalCreateResult{approval: approval, err: err}
}

func (s *Store) listToolApprovalsCommand(state *storeState, msg listToolApprovalsCmd) toolApprovalListResult {
	if _, durable := s.operationStore.(toolApprovalPersistence); durable {
		approvals, err := s.listDurableToolApprovals(msg.ctx, msg.taskID)
		return toolApprovalListResult{approvals: approvals, err: err}
	}
	approvals, err := s.handleListTaskToolApprovals(state, msg.taskID)
	return toolApprovalListResult{approvals: approvals, err: err}
}

func (s *Store) decideToolApprovalCommand(state *storeState, msg decideToolApprovalCmd) toolApprovalDecisionResult {
	if _, durable := s.operationStore.(toolApprovalPersistence); durable {
		result, decision, err := s.decideDurableToolApproval(msg.ctx, state, msg.taskID, msg.decision)
		return toolApprovalDecisionResult{result: result, decision: decision, err: err}
	}
	result, decision, err := s.handleDecideToolApproval(state, msg.taskID, msg.decision)
	if err == nil {
		err = s.saveSnapshot(state)
	}
	return toolApprovalDecisionResult{result: result, decision: decision, err: err}
}

func (s *Store) readToolApprovalCommand(state *storeState, msg readToolApprovalCmd) toolApprovalDecisionResult {
	if _, durable := s.operationStore.(toolApprovalPersistence); durable {
		return s.readDurableToolApproval(msg.ctx, state, msg.agentID, msg.assignmentID, msg.approvalID)
	}
	result, decision, approval, mutated, err := s.handleReadToolApproval(state, msg.agentID, msg.assignmentID, msg.approvalID)
	if err == nil && mutated {
		err = s.saveSnapshot(state)
	}
	return toolApprovalDecisionResult{approval: approval, result: result, decision: decision, mutated: mutated, err: err}
}

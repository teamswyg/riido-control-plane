package riidoaiserver

import "context"

// Keep the assignment, projection, optional history and ownership fence in one transaction.
func (s *DynamoDBAssignmentOperationStore) taskAgentCreationItems(ctx context.Context, record AssignmentOperationRecord, credentials AWSCredentials) ([]dynamoDBTransactWriteItem, error) {
	operation, err := assignmentOperationDynamoDBItem(record)
	if err != nil {
		return nil, err
	}
	projection, err := assignmentProjectionDynamoDBItem(record)
	if err != nil {
		return nil, err
	}
	marker := taskAgentDynamoKey(record.TaskID, record.AgentID, taskAgentGenerationSK)
	marker["generation"] = map[string]string{"S": taskAgentAssignmentGeneration(record.Assignment)}
	receipt := taskAgentDynamoKey(record.TaskID, record.AgentID, taskAgentExecutionReceiptSK(record.Assignment))
	receipt["assignment_id"] = map[string]string{"S": record.AssignmentID}
	receipt["task_id"] = map[string]string{"S": record.TaskID}
	receipt["agent_id"] = map[string]string{"S": record.AgentID}
	items := []dynamoDBTransactWriteItem{}
	for i, item := range []map[string]map[string]string{operation, projection, marker, receipt} {
		condition := ""
		if i < 2 {
			condition = "attribute_not_exists(pk) AND attribute_not_exists(sk)"
		}
		items = append(items, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: item, ConditionExpression: condition}})
	}
	if s.enableAgentHistory {
		history, err := agentHistoryOperationItem(record)
		if err != nil {
			return nil, err
		}
		items = append(items, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: history, ConditionExpression: "attribute_not_exists(pk) AND attribute_not_exists(sk)"}})
	}
	if s.enableExternalSessionFence && record.Assignment.ResumeSessionID != "" {
		claim, err := s.nativeSessionCreationClaim(ctx, record.Assignment, credentials)
		if err != nil {
			return nil, err
		}
		items = append(items, claim)
	}
	return items, nil
}

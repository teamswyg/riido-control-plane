package riidoaiserver

import (
	"context"

	"github.com/teamswyg/riido-contracts/assignment"
)

func (s *DynamoDBAssignmentOperationStore) externalLinkFence(ctx context.Context, credentials AWSCredentials, p AuthorizationResult, current externalSessionOwner, a Assignment, nativeID string) (dynamoDBTransactWriteItem, error) {
	if a.CreatedBy != p.PrincipalID {
		return dynamoDBTransactWriteItem{}, ErrAuthorizationForbidden
	}
	if !isTerminal(a.State) {
		return dynamoDBTransactWriteItem{}, errExternalSessionBusy
	}
	if err := s.nativeSessionAvailable(ctx, current, credentials); err != nil {
		return dynamoDBTransactWriteItem{}, err
	}
	// Also cover assignments created before the native ownership row existed:
	// recheck the execution generation in the same transaction as link.
	generation, active, err := s.loadTaskAgentDurableExecutions(ctx, a.TaskID, a.AgentID)
	if err != nil {
		return dynamoDBTransactWriteItem{}, err
	}
	for _, other := range active {
		if assignment.ResumeSessionIDForAssignment(other.Assignment) == nativeID || other.Assignment.ResumeSessionID == nativeID {
			return dynamoDBTransactWriteItem{}, errExternalSessionBusy
		}
	}
	condition := &dynamoDBTransactWriteConditionCheckAction{TableName: s.tableName, Key: taskAgentDynamoKey(a.TaskID, a.AgentID, taskAgentGenerationSK), ConditionExpression: "attribute_not_exists(pk)"}
	if generation != "" {
		condition.ConditionExpression = "generation = :generation"
		condition.ExpressionAttributeValues = map[string]map[string]string{":generation": {"S": generation}}
	}
	return dynamoDBTransactWriteItem{ConditionCheck: condition}, nil
}

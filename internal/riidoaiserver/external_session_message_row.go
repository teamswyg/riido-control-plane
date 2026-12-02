package riidoaiserver

import (
	"encoding/json"
	"time"
)

func externalMessagesPK(workspace, task string) string {
	return "CLI_EXTERNAL_MESSAGES#" + externalSessionDigest(workspace, task)
}

type externalSummaryMessage struct {
	ThreadID string                          `json:"thread_id"`
	Message  AIAgentTaskThreadHistoryMessage `json:"message"`
}

func (s *DynamoDBAssignmentOperationStore) externalMessagePut(job externalSessionJob, when time.Time) (dynamoDBTransactWriteItem, error) {
	message := externalSummaryMessage{job.ThreadID, AIAgentTaskThreadHistoryMessage{MessageID: job.ResultMessageID, Role: AIAgentTaskThreadMessageRoleUser, AssignmentID: job.AssignmentID, SourceMessageID: job.ID, AuthorPrincipalID: job.OwnerID, Body: job.Summary, ObservedAt: when}}
	raw, err := json.Marshal(message)
	if err != nil {
		return dynamoDBTransactWriteItem{}, err
	}
	item := sessionDynamoItem{"pk": {"S": externalMessagesPK(job.WorkspaceID, job.TaskID)}, "sk": {"S": job.ID}, "payload": {"S": string(raw)}}
	return dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: item, ConditionExpression: "attribute_not_exists(pk)"}}, nil
}

package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

func (s *DynamoDBAssignmentOperationStore) readExternalSessionJob(ctx context.Context, id string, credentials AWSCredentials) (externalSessionJob, bool, error) {
	var job externalSessionJob
	if !validExternalSessionJobID(id) {
		return job, false, ErrAuthorizationForbidden
	}
	item, found, err := s.getTaskAgentItem(ctx, externalSessionDynamoKey("JOB", id), credentials)
	if err != nil || !found {
		return job, false, err
	}
	if json.Unmarshal([]byte(dynamoDBStringValue(item, "payload")), &job) != nil || !job.valid() || job.ID != id || job.Revision != dynamoDBStringValue(item, "revision") {
		return externalSessionJob{}, false, errors.New("invalid external session job record")
	}
	return job, true, nil
}

func externalSessionJobPut(table, previousRevision string, next externalSessionJob) (dynamoDBTransactWriteItem, error) {
	if !next.valid() || next.Revision == previousRevision {
		return dynamoDBTransactWriteItem{}, errors.New("invalid external session job update")
	}
	data, err := json.Marshal(next)
	if err != nil {
		return dynamoDBTransactWriteItem{}, err
	}
	item := externalSessionDynamoKey("JOB", next.ID)
	item["payload"] = map[string]string{"S": string(data)}
	item["revision"] = map[string]string{"S": next.Revision}
	item[assignmentContextTTLAttribute] = map[string]string{"N": strconv.FormatInt(next.CreatedAt.Add(7*24*time.Hour).Unix(), 10)}
	put := &dynamoDBTransactWritePutAction{TableName: table, Item: item, ConditionExpression: "attribute_not_exists(pk)"}
	if previousRevision != "" {
		put.ConditionExpression = "revision = :expected"
		put.ExpressionAttributeValues = map[string]map[string]string{":expected": {"S": previousRevision}}
	}
	return dynamoDBTransactWriteItem{Put: put}, nil
}

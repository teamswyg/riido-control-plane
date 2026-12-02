package riidoaiserver

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// The durable row holds private input for the worker. HTTP handlers publish only
// externalJobStatus, after checking the current principal and work target.
type externalSessionJob struct {
	ID              string    `json:"job_id"`
	WorkspaceID     string    `json:"workspace_id"`
	TaskID          string    `json:"task_id"`
	ThreadID        string    `json:"thread_id"`
	OwnerID         string    `json:"owner_id"`
	LeaseID         string    `json:"lease_id"`
	Binding         string    `json:"binding"`
	Summary         string    `json:"summary"`
	State           string    `json:"state"`
	ResultMessageID string    `json:"result_message_id,omitempty"`
	Reason          string    `json:"reason,omitempty"`
	Revision        string    `json:"revision"`
	CreatedAt       time.Time `json:"created_at"`
	ExpiresAt       time.Time `json:"expires_at"`
}

func externalSessionJobID(actor, workspace, task, thread, key string) string {
	return "job_" + externalSessionDigest(actor, workspace, task, thread, key)
}

func validExternalSessionJobID(id string) bool {
	digest, ok := strings.CutPrefix(id, "job_")
	if !ok || len(digest) != 64 || digest != strings.ToLower(digest) {
		return false
	}
	_, err := hex.DecodeString(digest)
	return err == nil
}

func (j externalSessionJob) valid() bool {
	if !validExternalSessionJobID(j.ID) || !cliInstallationID(j.OwnerID) || !cliInstallationID(j.WorkspaceID) ||
		!cliInstallationID(j.TaskID) || !cliInstallationID(j.ThreadID) || j.Revision == "" || j.CreatedAt.IsZero() || !j.ExpiresAt.After(j.CreatedAt) {
		return false
	}
	switch j.State {
	case "queued", "applying", "canceled":
		return j.ResultMessageID == "" && j.Reason == ""
	case "applied":
		return j.ResultMessageID != "" && j.Reason == ""
	case "failed":
		return j.Reason != "" && j.ResultMessageID == ""
	}
	return false
}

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

package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

var errExternalJobMissing = errors.New("job not found")
var errExternalJobStarted = errors.New("job already started")

type externalJobStatus struct {
	ID              string    `json:"job_id"`
	WorkspaceID     string    `json:"workspace_id"`
	TaskID          string    `json:"work_id"`
	ThreadID        string    `json:"thread_id"`
	State           string    `json:"status"`
	ResultMessageID string    `json:"result_message_id,omitempty"`
	Reason          string    `json:"reason,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	ExpiresAt       time.Time `json:"expires_at"`
}

func (j externalSessionJob) status() externalJobStatus {
	return externalJobStatus{j.ID, j.WorkspaceID, j.TaskID, j.ThreadID, j.State, j.ResultMessageID, j.Reason, j.CreatedAt, j.ExpiresAt}
}

type externalJobAccess interface {
	accessExternalJob(context.Context, string, string, *SessionWriteTarget) (externalJobStatus, error)
}

func (s *Store) accessExternalJob(ctx context.Context, actor, id string, cancel *SessionWriteTarget) (externalJobStatus, error) {
	ops, ok := s.operationStore.(externalJobAccess)
	if !ok {
		return externalJobStatus{}, assignmentDependencyFailure(errors.New("job store unavailable"))
	}
	return ops.accessExternalJob(ctx, actor, id, cancel)
}

func (s *DynamoDBAssignmentOperationStore) accessExternalJob(ctx context.Context, actor, id string, cancel *SessionWriteTarget) (externalJobStatus, error) {
	var empty externalJobStatus
	creds, err := s.credentialsProvider.Credentials(ctx)
	if err != nil {
		return empty, err
	}
	read := func() (externalSessionJob, error) {
		job, ok, err := s.readExternalSessionJob(ctx, id, creds)
		if err != nil {
			return job, err
		}
		if !ok || job.OwnerID != actor || !s.now().Before(job.ExpiresAt) {
			return job, errExternalJobMissing
		}
		if cancel != nil && (cancel.WorkspaceID != job.WorkspaceID || cancel.TaskID != job.TaskID || cancel.ThreadID != job.ThreadID || cancel.Action != "job-cancel" || cancel.IdempotencyKey != id || cancel.LeaseID != "") {
			return job, errExternalJobMissing
		}
		return job, nil
	}
	job, err := read()
	if err != nil {
		return empty, err
	}
	if cancel == nil || job.State == "canceled" {
		return job.status(), nil
	}
	if job.State != "queued" {
		return empty, errExternalJobStarted
	}
	revision := job.Revision
	job.State = "canceled"
	job.Revision = externalSessionNonce()
	write, err := externalSessionJobPut(s.tableName, revision, job)
	if err != nil {
		return empty, err
	}
	payload, err := json.Marshal(struct{ TransactItems []dynamoDBTransactWriteItem }{[]dynamoDBTransactWriteItem{write}})
	if err != nil {
		return empty, err
	}
	_, err = doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBTransactWriteTarget, payload: payload, credentials: creds, httpClient: s.httpClient, now: s.now})
	if err == nil {
		return job.status(), nil
	}
	// Recheck after contention or an ambiguous acknowledgement.
	current, readErr := read()
	if readErr != nil {
		return empty, readErr
	}
	if current.State == "canceled" {
		return current.status(), nil
	}
	if current.State != "queued" {
		return empty, errExternalJobStarted
	}
	return empty, err
}

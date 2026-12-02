package riidoaiserver

import (
	"context"
	"encoding/json"
	"time"
)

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
		if !ok || job.OwnerID != actor || !s.now().Before(job.CreatedAt.Add(7*24*time.Hour)) {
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
	if job.State != "queued" || !s.now().Before(job.ExpiresAt) {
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

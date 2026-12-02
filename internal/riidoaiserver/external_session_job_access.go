package riidoaiserver

import (
	"context"
	"errors"
	"time"
)

var (
	errExternalJobMissing = errors.New("job not found")
	errExternalJobStarted = errors.New("job already started")
)

type externalJobStatus struct {
	UnappliedSummary string    `json:"unapplied_summary,omitempty"`
	ID               string    `json:"job_id"`
	WorkspaceID      string    `json:"workspace_id"`
	TaskID           string    `json:"work_id"`
	ThreadID         string    `json:"thread_id"`
	State            string    `json:"status"`
	ResultMessageID  string    `json:"result_message_id,omitempty"`
	Reason           string    `json:"reason,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	ExpiresAt        time.Time `json:"expires_at"`
}

func (j externalSessionJob) status() externalJobStatus {
	status := externalJobStatus{ID: j.ID, WorkspaceID: j.WorkspaceID, TaskID: j.TaskID, ThreadID: j.ThreadID, State: j.State, ResultMessageID: j.ResultMessageID, Reason: j.Reason, CreatedAt: j.CreatedAt, ExpiresAt: j.ExpiresAt}
	if j.State == "failed" && j.Reason == "session_forked" {
		status.UnappliedSummary = j.Summary
	}
	return status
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

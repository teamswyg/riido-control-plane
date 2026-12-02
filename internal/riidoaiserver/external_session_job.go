package riidoaiserver

import (
	"encoding/hex"
	"strings"
	"time"
)

// The durable row holds private input for the worker. HTTP handlers publish only
// externalJobStatus, after checking the current principal and work target.
type externalSessionJob struct {
	RequestKey      string    `json:"request_key,omitempty"`
	NativeOwnerKey  string    `json:"native_owner_key,omitempty"`
	AssignmentID    string    `json:"assignment_id,omitempty"`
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

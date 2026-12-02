package riidoaiserver

import (
	"context"

	"github.com/teamswyg/riido-contracts/assignment"
)

func (s *DynamoDBAssignmentOperationStore) replayExternalSummary(ctx context.Context, creds AWSCredentials, id, actor string, target SessionWriteTarget) (externalJobStatus, bool, error) {
	job, found, err := s.readExternalSessionJob(ctx, id, creds)
	if !found || err != nil {
		return externalJobStatus{}, false, err
	}
	if job.OwnerID != actor || job.target() != target {
		return externalJobStatus{}, false, errExternalSessionRequestConflict
	}
	return job.status(), true, nil
}

// A retained thread can advance to a different assignment. Its job may follow
// that assignment only if it still points to the exact provider session.
func (s *DynamoDBAssignmentOperationStore) externalJobMatchesThread(ctx context.Context, creds AWSCredentials, job externalSessionJob, thread AIAgentTaskThreadRecord) (bool, error) {
	if thread.AssignmentID == job.AssignmentID {
		return true, nil
	}
	projection, found, err := s.loadAssignmentProjection(ctx, thread.AssignmentID, creds)
	if err != nil || !found {
		return false, err
	}
	a := projection.Assignment
	if a.ID != thread.AssignmentID || a.WorkspaceID != job.WorkspaceID || a.TaskID != job.TaskID || a.AgentID != thread.AgentID {
		return false, nil
	}
	native := assignment.ResumeSessionIDForAssignment(a)
	return native != "" && externalSessionOwnerKey(a.RuntimeProvider, native)["pk"]["S"] == job.NativeOwnerKey, nil
}

package riidoaiserver

import (
	"context"
	"errors"
	"slices"
	"strings"
)

func (s *Store) listDurableToolApprovals(ctx context.Context, taskID string) ([]ToolApprovalRequest, error) {
	taskID = strings.TrimSpace(taskID)
	if taskID == "" {
		return nil, errors.New("task_id is required")
	}
	records, err := s.operationStore.(toolApprovalPersistence).ListStoredToolApprovals(ctx, taskID)
	if err != nil {
		return nil, assignmentDependencyFailure(err)
	}
	approvals := make([]ToolApprovalRequest, 0, len(records))
	for _, record := range records {
		approvals = append(approvals, record.Request)
	}
	slices.SortFunc(approvals, compareToolApprovals)
	return approvals, nil
}

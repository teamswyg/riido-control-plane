package riidoaiserver

import "context"

type agentSnapshotProjectionReaderKey struct{}

func (s *agentSnapshotSyncState) repairMissedProjection(ctx context.Context, candidates []AIAgentTaskThreadRecord) error {
	reader, _ := ctx.Value(agentSnapshotProjectionReaderKey{}).(AssignmentProjectionReader)
	if reader == nil || len(candidates) == 0 {
		return nil
	}
	repairs, err := loadThreadHistoryRepairs(ctx, reader, candidates)
	if err != nil {
		return err
	}
	changed := false
	for _, repair := range repairs {
		if s.view.applyAssignmentProjectionToTaskThread(repair.thread, repair.projection, repair.diagnostics) {
			changed = true
		}
	}
	if !changed {
		return nil
	}
	// The modified private view is never delivered. Revalidate and commit through
	// the real repair path, then always load committed storage again.
	s.view = nil
	_, err = s.client.reconcileThreadHistoryProjections(ctx, s.principal, "", reader, nil)
	return err
}

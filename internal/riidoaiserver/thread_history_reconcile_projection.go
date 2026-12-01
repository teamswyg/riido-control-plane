package riidoaiserver

import "context"

func loadThreadHistoryRepairs(ctx context.Context, reader AssignmentProjectionReader, candidates []AIAgentTaskThreadRecord) ([]threadHistoryProjectionRepair, error) {
	var repairs []threadHistoryProjectionRepair
	for _, thread := range candidates {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		projection, ok, err := reader.LoadAssignmentProjection(ctx, thread.AssignmentID)
		if err != nil {
			return nil, err
		}
		if !ok || !assignmentProjectionMatchesTaskThread(thread, projection) || !assignmentStateCanRepairTaskThread(projection.Assignment.State) {
			continue
		}
		diagnostics, err := queueDiagnosticsFromAssignmentProjection(ctx, reader, projection)
		if err != nil {
			return nil, err
		}
		repairs = append(repairs, threadHistoryProjectionRepair{thread, projection, diagnostics})
	}
	return repairs, nil
}

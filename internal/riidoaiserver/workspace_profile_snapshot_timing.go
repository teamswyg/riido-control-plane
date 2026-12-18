package riidoaiserver

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type workspaceProfileSnapshotTimingKey struct{}

type workspaceProfileSnapshotTiming struct {
	mu      sync.Mutex
	started time.Time
	stages  map[string]time.Duration
}

func withWorkspaceProfileSnapshotTiming(ctx context.Context) (context.Context, *workspaceProfileSnapshotTiming) {
	timing := &workspaceProfileSnapshotTiming{started: time.Now(), stages: make(map[string]time.Duration)}
	return context.WithValue(ctx, workspaceProfileSnapshotTimingKey{}, timing), timing
}

func recordWorkspaceProfileSnapshotStage(ctx context.Context, stage string, elapsed time.Duration) {
	timing, _ := ctx.Value(workspaceProfileSnapshotTimingKey{}).(*workspaceProfileSnapshotTiming)
	if timing == nil {
		return
	}
	timing.mu.Lock()
	timing.stages[stage] += elapsed
	timing.mu.Unlock()
}

func (t *workspaceProfileSnapshotTiming) observe(ctx context.Context, snapshotErr error) {
	elapsed := time.Since(t.started)
	if elapsed < slowAIAgentOperationHold {
		return
	}
	traceID, _ := traceCorrelationFromContext(ctx)
	attributes := []any{
		"duration_ms", elapsed.Milliseconds(), "snapshot_ok", snapshotErr == nil,
		"cancelled", ctx.Err() != nil, "trace_id", traceID,
	}
	t.mu.Lock()
	for _, stage := range []string{"operation_wait", "read_queue_wait", "snapshot_load", "snapshot_items", "snapshot_decode", "snapshot_restore", "projection"} {
		attributes = append(attributes, stage+"_ms", t.stages[stage].Milliseconds())
	}
	t.mu.Unlock()
	slog.InfoContext(ctx, "ai_agent_workspace_profile_snapshot_timing", attributes...)
}

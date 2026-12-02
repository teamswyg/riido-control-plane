package riidoaiserver

import (
	"context"
	"log/slog"
	"time"
)

type threadHistoryTimingContextKey struct{}

type threadHistoryTiming struct {
	started                                     time.Time
	stage                                       string
	success                                     bool
	auth, reconcile, history, reaction          time.Duration
	operationWait, snapshotReload, snapshotSave time.Duration
}

func (t *threadHistoryTiming) advance(next string) {
	elapsed := time.Since(t.started)
	switch t.stage {
	case "authorization":
		t.auth = elapsed
	case "projection_reconcile":
		t.reconcile = elapsed - t.auth
	case "thread_history":
		t.history = elapsed - t.auth - t.reconcile
	case "reaction_schedule":
		t.reaction = elapsed - t.auth - t.reconcile - t.history
	}
	t.stage = next
}

func (t *threadHistoryTiming) observe(ctx context.Context, route string) {
	elapsed := time.Since(t.started)
	if elapsed < time.Second {
		return
	}
	stage := t.stage
	t.advance("")
	traceID, _ := traceCorrelationFromContext(ctx)
	slog.InfoContext(ctx, "ai_agent_thread_history_timing",
		"route", route,
		"stage", stage, "success", t.success, "cancelled", ctx.Err() != nil,
		"duration_ms", elapsed.Milliseconds(), "auth_ms", t.auth.Milliseconds(),
		"reconcile_ms", t.reconcile.Milliseconds(), "history_ms", t.history.Milliseconds(),
		"reaction_ms", t.reaction.Milliseconds(), "operation_wait_ms", t.operationWait.Milliseconds(),
		"snapshot_reload_ms", t.snapshotReload.Milliseconds(), "snapshot_save_ms", t.snapshotSave.Milliseconds(),
		"trace_id", traceID)
}

func threadHistoryTimingFromContext(ctx context.Context) *threadHistoryTiming {
	timing, _ := ctx.Value(threadHistoryTimingContextKey{}).(*threadHistoryTiming)
	return timing
}

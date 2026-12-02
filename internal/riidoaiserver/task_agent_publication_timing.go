package riidoaiserver

import (
	"context"
	"log"
	"time"
)

// Durations distinguish queue contention from the membership reload/save path.
// Do not log task, comment, prompt, or credential values.
func logTaskAgentPublicationTiming(ctx context.Context, started time.Time, lockWait time.Duration, err error) {
	total := time.Since(started)
	_, stage := failureStages(err)
	traceID, spanID := traceCorrelationFromContext(ctx)
	log.Printf("event=agent_publication_timing duration_ms=%d lock_wait_ms=%d membership_ms=%d failure_kind=%q cause_stage=%q trace_id=%q span_id=%q",
		total.Milliseconds(), lockWait.Milliseconds(), (total - lockWait).Milliseconds(), failureKind(ctx, err), stage, traceID, spanID)
}

package riidoaiserver

import (
	"context"
	"errors"
	"log"
	"strings"
)

const readyStartFailurePrefix = "assignment Ready acknowledgement was not confirmed; execution did not start; "

// Cancellation is an execution outcome, not proof of a user cancellation.
// Observe this explicit start failure without rewriting that terminal outcome.
func observeAssignmentStartFailure(ctx context.Context, state *storeState, event TaskEvent) {
	phase, cause, ok := assignmentStartFailureDiagnostic(event)
	if !ok {
		return
	}
	provider := boundedProvider(state.assignments[event.AssignmentID].RuntimeProvider)
	ref := providerHealthDeviceRef(event.AssignmentID)
	traceID, spanID := traceCorrelationFromContext(ctx)
	log.Printf("event=assignment_start_failed provider=%q failure_phase=%q failure_cause=%q execution_started=false assignment_ref=%q trace_id=%q span_id=%q", provider, phase, cause, ref, traceID, spanID)
	_, span := StartTraceSpan(ctx, nil, TraceSpanStart{Name: "assignment start failed", Kind: TraceSpanKindInternal, Attributes: []TraceAttribute{
		StringTraceAttribute("riido.assignment.provider", provider),
		StringTraceAttribute("riido.assignment.failure_phase", phase),
		StringTraceAttribute("riido.assignment.failure_cause", cause),
		StringTraceAttribute("riido.assignment.ref", ref),
	}})
	span.RecordError(errors.New("assignment execution did not start"))
	span.End()
}

func assignmentStartFailureDiagnostic(event TaskEvent) (string, string, bool) {
	if (event.Type != EventAssignmentFailed && event.Type != EventAssignmentCancelled) ||
		(event.State != AssignmentFailed && event.State != AssignmentCancelled) ||
		!strings.HasPrefix(event.Message, readyStartFailurePrefix) {
		return "", "", false
	}
	phase, cause := "unknown", "unknown"
	// Only fixed scalar categories leave this parser, never the original message.
	message := strings.TrimPrefix(event.Message, readyStartFailurePrefix)
	if len(message) > 2048 {
		message = message[:2048]
	}
	for _, field := range strings.Fields(strings.NewReplacer("{", " ", "}", " ").Replace(message)) {
		key, value, _ := strings.Cut(field, "=")
		if key == "phase" && phase == "unknown" {
			switch value {
			case "assignment_lookup", "ready_report", "acknowledgement_validation":
				phase = value
			}
		}
		if key == "cause" && cause == "unknown" {
			switch value {
			case "cancelled", "deadline_exceeded", "authority_missing", "event_identity_invalid", "assignment_lease_invalid", "http_error", "response_decode_failed", "unexpected_eof", "transport_error":
				cause = value
			}
		}
	}
	return phase, cause, true
}

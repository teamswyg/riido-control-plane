package riidoaiserver

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"
)

func TestReadyStartCancellationRemainsAnObservableError(t *testing.T) {
	var output bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previous) })
	recorder := &recordingTraceRecorder{}
	ctx := WithTraceRecorder(context.Background(), recorder)
	event := TaskEvent{
		AssignmentID: "private-assignment", Type: EventAssignmentCancelled, State: AssignmentCancelled,
		Message: readyStartFailurePrefix + "phase=unknown cause=cancelled last_report={phase=ready_report cause=cancelled} attempts=1 bearer-private",
	}
	state := &storeState{assignments: map[string]Assignment{event.AssignmentID: {RuntimeProvider: "claude"}}}
	observeCommittedAssignmentEvent(ctx, state, event)
	for _, want := range []string{"event=assignment_start_failed", `failure_phase="ready_report"`, `failure_cause="cancelled"`, "execution_started=false"} {
		if !strings.Contains(output.String(), want) {
			t.Fatalf("missing %s in bounded error log", want)
		}
	}
	for _, secret := range []string{"private-assignment", "bearer-private", readyStartFailurePrefix} {
		if strings.Contains(output.String(), secret) {
			t.Fatal("raw diagnostic leaked")
		}
	}
	spans := recorder.snapshot()
	if len(spans) != 1 || spans[0].Name != "assignment start failed" || len(spans[0].Errors) != 1 || !spans[0].Ended {
		t.Fatalf("start failure trace = %+v", spans)
	}
	if event.State != AssignmentCancelled {
		t.Fatal("observation changed terminal outcome")
	}
}

func TestReadyStartFailureExcludesOrdinaryCancellationAndCompletedRuns(t *testing.T) {
	for _, event := range []TaskEvent{
		{Type: EventAssignmentCancelled, State: AssignmentCancelled, Message: "Execution cancelled by user"},
		{Type: EventAssignmentCompleted, State: AssignmentCompleted, Message: readyStartFailurePrefix + "cause=cancelled"},
		{Type: EventAssignmentFailed, State: AssignmentRunning, Message: readyStartFailurePrefix + "cause=cancelled"},
	} {
		if _, _, ok := assignmentStartFailureDiagnostic(event); ok {
			t.Fatal("ordinary cancellation or nonterminal event became a start failure")
		}
	}
}

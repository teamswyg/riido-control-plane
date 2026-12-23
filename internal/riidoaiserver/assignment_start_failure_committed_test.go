package riidoaiserver

import (
	"context"
	"testing"
	"time"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

func TestReadyStartFailureObservesOnlyCommittedEventOnce(t *testing.T) {
	for _, conflicts := range []int{0, 1, 3} {
		a := Assignment{ID: "asn", TaskID: "task", AgentID: "agent", RuntimeProvider: "claude", State: AssignmentRunning, UpdatedAt: time.Now()}
		ops := &conditionalTestOperations{projection: AssignmentProjection{Assignment: a, LastEventSeq: 10}, conflictsRemaining: conflicts}
		store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
		recorder := &recordingTraceRecorder{}
		ctx := WithTraceRecorder(context.Background(), recorder)
		req := AgentEventRequest{
			AssignmentID: a.ID, TaskID: a.TaskID, State: AssignmentCancelled, EventType: EventAssignmentCancelled,
			Message:  readyStartFailurePrefix + "phase=unknown cause=cancelled last_report={phase=ready_report cause=cancelled} attempts=1",
			Metadata: map[string]string{metadatakeys.AssignmentEventKey.String(): "ready-failure-key", metadatakeys.AssignmentResultStatus.String(): "cancelled"},
		}
		_, err := store.RecordAgentEvent(ctx, a.AgentID, req)
		if err == nil {
			_, err = store.RecordAgentEvent(ctx, a.AgentID, req)
			if err != nil {
				t.Fatal(err)
			}
		}
		count := 0
		for _, span := range recorder.snapshot() {
			if span.Name == "assignment start failed" {
				count++
			}
		}
		want := 1
		if conflicts == 3 {
			want = 0
		}
		store.Close()
		if count != want {
			t.Fatalf("conflicts=%d observations=%d want=%d", conflicts, count, want)
		}
	}
}

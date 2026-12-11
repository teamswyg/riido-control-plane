package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

func TestLatePollAndHeartbeatKeepOriginalProviderFailure(t *testing.T) {
	for _, route := range []string{"poll", "heartbeat"} {
		t.Run(route, func(t *testing.T) {
			now := time.Now()
			a := Assignment{ID: "a", TaskID: "t", AgentID: "agent", State: AssignmentRunning, CreatedAt: now.Add(-time.Hour), UpdatedAt: now.Add(-3 * time.Minute)}
			ops := &terminalLeaseOperations{conditionalTestOperations: conditionalTestOperations{projection: AssignmentProjection{Assignment: a, LastEventSeq: 20}}}
			store := NewStoreWithConfig(StoreConfig{OperationStore: ops})
			defer store.Close()
			state := newStoreState()
			applyAssignmentToState(&state, a)
			_, err := store.RecordAgentEvent(context.Background(), "agent", AgentEventRequest{AssignmentID: "a", TaskID: "t", State: AssignmentFailed, EventType: EventAssignmentFailed, Message: "semantic idle timeout"})
			if err != nil {
				t.Fatal(err)
			}
			switch route {
			case "poll":
				_, _, _, _, err = store.handlePoll(context.Background(), &state, "agent", PollRequest{}, true)
			case "heartbeat":
				var mutations []heartbeatMutation
				_, mutations, err = store.handleHeartbeat(context.Background(), &state, "agent", AgentHeartbeatRequest{ActiveAssignmentIDs: []string{"a"}})
				for _, m := range mutations {
					if len(m.events) != 0 {
						t.Fatal("published a replacement terminal event")
					}
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(ops.records) != 1 || state.assignments["a"].State != AssignmentFailed {
				t.Fatalf("records=%d state=%s", len(ops.records), state.assignments["a"].State)
			}
			events := ops.records[0].Events
			if len(events) != 1 || events[0].Message != "semantic idle timeout" {
				t.Fatalf("failure changed: %+v", events)
			}
		})
	}
}

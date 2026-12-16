package riidoaiserver

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestReplayTextPreservesInterleavedChangesAndCallerOrder(t *testing.T) {
	var original, loaded []AssignmentOperationRecord
	last := make(map[string]int)
	for _, entry := range []struct {
		id, prompt, instruction string
		seq                     int64
	}{
		{"asn-000001", "first", "rule", 1},
		{"asn-000002", "other", "rule2", 2},
		{"asn-000001", "first", "rule", 3},
		{"asn-000001", "new", "rule", 5},
		{"asn-000002", "other", "updated", 6},
		{"asn-000001", "new", "updated", 4},
	} {
		record := replayOperationRecord("task", entry.id, "agent", AssignmentRunning, entry.seq, time.Unix(entry.seq, 0).UTC())
		record.Assignment.Prompt = strings.Clone(entry.prompt)
		record.Assignment.AgentInstruction = strings.Clone(entry.instruction)
		original = append(original, record)
		shareReplayText(loaded, last, &record.Assignment)
		loaded = append(loaded, record)
	}
	state, err := stateFromAssignmentOperations(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original, loaded) {
		t.Fatal("replay changed records or caller order")
	}
	a, b := state.assignments["asn-000001"], state.assignments["asn-000002"]
	if a.Prompt != "new" || a.AgentInstruction != "rule" || b.Prompt != "other" || b.AgentInstruction != "updated" || len(state.events["task"]) != 6 {
		t.Fatal("lost text revision or event during replay")
	}
}

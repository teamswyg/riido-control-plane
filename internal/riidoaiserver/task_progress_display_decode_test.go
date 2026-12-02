package riidoaiserver

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSavedProgressDecodeMatchesPreviousTwoPass(t *testing.T) {
	for i, raw := range savedProgressDecodeCases() {
		for _, seeded := range []bool{false, true} {
			seed := func() AIAgentTaskThreadRecord {
				if !seeded {
					return AIAgentTaskThreadRecord{}
				}
				return AIAgentTaskThreadRecord{TaskID: "seed", Lines: []AgentThreadProgressLine{{Seq: 99, Message: "seed", displayMessage: "seed"}}}
			}
			got, want := seed(), previousDisplayThread(seed())
			err := json.Unmarshal([]byte(raw), &got)
			previousErr := json.Unmarshal([]byte(raw), &want)
			if !sameSavedProgressDecodeError(err, previousErr) || err == nil && !reflect.DeepEqual(got, AIAgentTaskThreadRecord(want)) {
				t.Fatalf("thread case=%d seeded=%t: errors %v / %v; values equal=%t", i, seeded, err, previousErr, reflect.DeepEqual(got, AIAgentTaskThreadRecord(want)))
			}
			event := AgentThreadProgressEvent{ThreadID: "seed", Lines: seed().Lines}
			old := previousDisplayEvent(AgentThreadProgressEvent{ThreadID: "seed", Lines: seed().Lines})
			err, previousErr = json.Unmarshal([]byte(raw), &event), json.Unmarshal([]byte(raw), &old)
			if !sameSavedProgressDecodeError(err, previousErr) || err == nil && !reflect.DeepEqual(event, AgentThreadProgressEvent(old)) {
				t.Fatalf("event case=%d seeded=%t: errors %v / %v", i, seeded, err, previousErr)
			}
		}
	}
}

func sameSavedProgressDecodeError(got, want error) bool {
	if reflect.TypeOf(got) != reflect.TypeOf(want) {
		return false
	}
	return got == nil || got.Error() == want.Error()
}

func TestSavedProgressDecodeNilReceiverMatchesPrevious(t *testing.T) {
	for _, raw := range []string{`null`, `{}`, `{"lines":[]}`} {
		var thread *AIAgentTaskThreadRecord
		var previous *previousDisplayThread
		if reflect.TypeOf(thread.UnmarshalJSON([]byte(raw))) != reflect.TypeOf(previous.UnmarshalJSON([]byte(raw))) {
			t.Fatal("nil thread receiver error changed")
		}
		var event *AgentThreadProgressEvent
		var previousEvent *previousDisplayEvent
		if reflect.TypeOf(event.UnmarshalJSON([]byte(raw))) != reflect.TypeOf(previousEvent.UnmarshalJSON([]byte(raw))) {
			t.Fatal("nil event receiver error changed")
		}
	}
}

package riidoaiserver

import (
	"net/http"
	"strings"
	"testing"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

func recordAssignmentQuestionHTTPEvents(t *testing.T, handler http.Handler, assigned AIAgentTaskActionResponse) string {
	t.Helper()
	var polled PollResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v1/agents/agent-editor/poll",
		PollRequest{DaemonID: "daemon-example", DeviceID: "device-example", RuntimeID: "runtime-example"}, http.StatusOK, &polled)
	if polled.Action != PollStart || polled.Assignment == nil || polled.Assignment.ID != assigned.AssignmentID {
		t.Fatalf("assignment did not reach the runtime: %+v", polled)
	}
	if !strings.Contains(polled.Assignment.Prompt, "Prepare a brochure for the spring workshop.") {
		t.Fatal("assignment prompt omitted the task document")
	}
	event := AgentEventRequest{
		AssignmentID: assigned.AssignmentID,
		TaskID:       assigned.TaskID,
		DaemonID:     "daemon-example",
		DeviceID:     "device-example",
		RuntimeID:    "runtime-example",
		State:        AssignmentReady,
		EventType:    EventAssignmentReady,
		Metadata:     map[string]string{"lease_token": polled.Assignment.LeaseToken},
	}
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v1/agents/agent-editor/events", event, http.StatusOK, nil)
	event.State, event.EventType = AssignmentRunning, EventAssignmentRunning
	event.Message, event.Metadata = "Reviewing the supplied brochure requirements.", nil
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v1/agents/agent-editor/events", event, http.StatusOK, nil)

	const question = "What date should appear on the workshop brochure?"
	event.EventType, event.Message = EventAssignmentStateUpdated, question
	event.Metadata = map[string]string{
		metadatakeys.AssignmentResultStatus.String(): "needs_input",
		metadatakeys.AssignmentEventKey.String():     "brochure-question",
	}
	var recorded AgentEventResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v1/agents/agent-editor/events", event, http.StatusOK, &recorded)
	if recorded.Assignment == nil || recorded.Assignment.State != AssignmentCompleted || recorded.Event.Message != question {
		t.Fatalf("clarification did not finish the runtime turn: %+v", recorded)
	}
	var replay AgentEventResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v1/agents/agent-editor/events", event, http.StatusOK, &replay)
	if replay.Event.EventID != recorded.Event.EventID || replay.Event.Seq != recorded.Event.Seq {
		t.Fatalf("question retry created another event: %+v", replay.Event)
	}
	return question
}

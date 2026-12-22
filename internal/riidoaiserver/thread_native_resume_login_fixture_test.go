package riidoaiserver

import (
	"net/http"
	"testing"
)

func (f *nativeResumeHTTPFixture) failProviderLogin(t *testing.T, first AIAgentTaskActionResponse, poll PollRequest, pin string) {
	t.Helper()
	for _, phase := range []struct {
		state AssignmentState
		kind  string
	}{{AssignmentReady, EventAssignmentReady}, {AssignmentRunning, EventAssignmentRunning}, {AssignmentFailed, EventAssignmentFailed}} {
		f.post(t, "/v1/agents/"+first.AgentID+"/events", AgentEventRequest{AssignmentID: first.AssignmentID, TaskID: first.TaskID, DaemonID: poll.DaemonID, DeviceID: poll.DeviceID, RuntimeID: poll.RuntimeID, State: phase.state, EventType: phase.kind, ProviderSessionID: pin, Message: "Run `claude auth login` and retry."}, http.StatusOK, nil)
	}
}

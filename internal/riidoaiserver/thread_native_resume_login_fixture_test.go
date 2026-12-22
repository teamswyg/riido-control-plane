package riidoaiserver

import (
	"net/http"
	"testing"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

func (f *nativeResumeHTTPFixture) failProviderLogin(t *testing.T, first AIAgentTaskActionResponse, poll PollRequest, pin string) {
	t.Helper()
	message := "Failed to authenticate. API Error: 401"
	if f.client.agents[first.AgentID].RuntimeKind == RuntimeKindClaudeCode {
		message = "Run `claude auth login` and retry."
	}
	for _, phase := range []struct {
		state AssignmentState
		kind  string
	}{{AssignmentReady, EventAssignmentReady}, {AssignmentRunning, EventAssignmentRunning}, {AssignmentFailed, EventAssignmentFailed}} {
		f.post(t, "/v1/agents/"+first.AgentID+"/events", AgentEventRequest{AssignmentID: first.AssignmentID, TaskID: first.TaskID, DaemonID: poll.DaemonID, DeviceID: poll.DeviceID, RuntimeID: poll.RuntimeID, State: phase.state, EventType: phase.kind, ProviderSessionID: pin, Message: message, Metadata: map[string]string{metadatakeys.AssignmentFailureCategory.String(): "provider_result_failed"}}, http.StatusOK, nil)
	}
}

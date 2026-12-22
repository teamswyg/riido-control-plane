package riidoaiserver

import (
	"net/http"
	"strings"
	"testing"
)

func TestHTTPProviderLoginRetryRejectsDifferentInstruction(t *testing.T) {
	f := newNativeResumeHTTPFixture(t)
	var first AIAgentTaskActionResponse
	f.post(t, f.base+"/tasks/task-new/agent-assignments", AssignAIAgentTaskRequest{AgentID: "agent-owned-codex", RequestID: "initial", Instruction: "Summarize the sample document."}, http.StatusAccepted, &first)
	poll := PollRequest{DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev"}
	leased, err := f.store.PollAgent(t.Context(), first.AgentID, poll)
	if err != nil || leased.Assignment == nil {
		t.Fatal("missing initial lease", err)
	}
	f.failProviderLogin(t, first, poll, "")

	path := f.base + "/tasks/task-new/threads/" + first.ThreadID + "/messages"
	input := CreateAIAgentTaskThreadMessageRequest{Body: "Continue after signing in.", RequestID: "retry"}
	var next, replay AIAgentTaskActionResponse
	f.post(t, path, input, http.StatusAccepted, &next)
	f.post(t, path, CreateAIAgentTaskThreadMessageRequest{Body: "A different instruction", RequestID: "other"}, http.StatusConflict, nil)
	f.post(t, path, input, http.StatusAccepted, &replay)
	if next.AssignmentID == first.AssignmentID || replay.AssignmentID != next.AssignmentID {
		t.Fatal("conflicting reply changed the linked retry")
	}
	work, err := f.store.PollAgent(t.Context(), first.AgentID, poll)
	if err != nil || work.Assignment == nil || work.Assignment.ID != next.AssignmentID || work.Assignment.ResumeSessionID != "" ||
		!strings.Contains(work.Assignment.Prompt, input.Body) || strings.Contains(work.Assignment.Prompt, "A different instruction") {
		t.Fatal("conflicting reply replaced the accepted retry instruction", err)
	}
}

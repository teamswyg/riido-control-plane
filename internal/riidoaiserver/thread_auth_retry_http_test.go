package riidoaiserver

import (
	"net/http"
	"strings"
	"testing"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

// RIID-9350: when the provider rejected the sign-in before any session was
// pinned, the request never ran. After signing in again, a reply in the same
// thread starts one linked execution instead of asking for a new comment.
func TestHTTPReplyAfterProviderSignInFailureStartsLinkedExecution(t *testing.T) {
	f := newNativeResumeHTTPFixture(t)
	var first AIAgentTaskActionResponse
	f.post(t, f.base+"/tasks/task-new/agent-assignments", AssignAIAgentTaskRequest{AgentID: "agent-owned-codex", RequestID: "first", Instruction: "Summarize the spec."}, http.StatusAccepted, &first)
	poll := PollRequest{DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev"}
	leased, err := f.store.PollAgent(t.Context(), first.AgentID, poll)
	if err != nil || leased.Assignment == nil {
		t.Fatal("missing lease", err)
	}
	event := AgentEventRequest{AssignmentID: first.AssignmentID, TaskID: first.TaskID, DaemonID: poll.DaemonID, DeviceID: poll.DeviceID, RuntimeID: poll.RuntimeID}
	events := "/v1/agents/" + first.AgentID + "/events"
	event.State, event.EventType = AssignmentReady, EventAssignmentReady
	f.post(t, events, event, http.StatusOK, nil)
	event.State, event.EventType = AssignmentRunning, EventAssignmentRunning
	f.post(t, events, event, http.StatusOK, nil)
	event.State, event.EventType = AssignmentFailed, EventAssignmentFailed
	event.Message = "Failed to authenticate. API Error: 401 invalid authentication credentials"
	event.Metadata = map[string]string{metadatakeys.AssignmentFailureCategory.String(): providerAuthFailureCategory}
	f.post(t, events, event, http.StatusOK, nil)

	input := CreateAIAgentTaskThreadMessageRequest{Body: "다시 로그인했어요. 이어서 해 주세요.", RequestID: "reply", SourceMessageID: "reply-comment"}
	path := f.base + "/tasks/task-new/threads/" + first.ThreadID + "/messages"
	f.token = "native-teammate-token"
	f.post(t, path, input, http.StatusForbidden, nil)
	f.token = "native-owner-token"
	var next, replay AIAgentTaskActionResponse
	f.post(t, path, input, http.StatusAccepted, &next)
	f.post(t, path, input, http.StatusAccepted, &replay)
	if next.AssignmentID == first.AssignmentID || next.AssignmentID != replay.AssignmentID {
		t.Fatal("reply did not create exactly one new execution")
	}
	work, err := f.store.PollAgent(t.Context(), first.AgentID, poll)
	if err != nil || work.Assignment == nil || work.Assignment.ID != next.AssignmentID || work.Assignment.ResumeSessionID != "" ||
		!strings.Contains(work.Assignment.Prompt, input.Body) || !strings.Contains(work.Assignment.Prompt, "Summarize the spec.") {
		t.Fatal("new execution missing reply or original request", err)
	}
	history, err := f.client.ListAIAgentTaskThreadHistory(t.Context(), AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}, first.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range history.Threads {
		if row.ThreadID == next.ThreadID && row.ParentThreadID == first.ThreadID && row.ConversationID == first.ThreadID {
			return
		}
	}
	t.Fatal("reply lost original conversation")
}

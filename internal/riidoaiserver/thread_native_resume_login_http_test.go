package riidoaiserver

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestHTTPThreadReplyAfterProviderLoginFailureStartsFreshRun(t *testing.T) {
	for _, agentID := range []string{"agent-owned-codex", "agent-owned-claude"} {
		for _, pin := range []string{"", "login-only-session"} {
			t.Run(agentID+"/"+pin, func(t *testing.T) {
				f := newNativeResumeHTTPFixture(t)
				makeDefaultDeviceFresh(f.client, time.Now())
				agent := f.client.agents[agentID]
				agent.WorkStatus = AgentWorkStatusIdle
				agent.Visibility = AgentVisibilityPublic
				f.client.agents[agentID] = agent
				var first AIAgentTaskActionResponse
				f.post(t, f.base+"/tasks/task-new/agent-assignments", AssignAIAgentTaskRequest{AgentID: agentID, RequestID: "login-run", Instruction: "Adjust the sample widget"}, http.StatusAccepted, &first)
				pollReq := PollRequest{DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: agent.RuntimeID}
				if poll, err := f.store.PollAgent(t.Context(), agentID, pollReq); err != nil || poll.Assignment == nil {
					t.Fatal("initial run was not claimed", err)
				}
				f.failProviderLogin(t, first, pollReq, pin)
				var next AIAgentTaskActionResponse
				body := mentionHTML(agentID) + " Continue after signing in."
				f.token = "native-teammate-token"
				f.post(t, f.base+"/tasks/task-new/threads/"+first.ThreadID+"/messages", CreateAIAgentTaskThreadMessageRequest{Body: body, RequestID: "login-retry"}, http.StatusForbidden, nil)
				f.token = "native-owner-token"
				f.post(t, f.base+"/tasks/task-new/threads/"+first.ThreadID+"/messages", CreateAIAgentTaskThreadMessageRequest{Body: body, RequestID: "login-retry"}, http.StatusAccepted, &next)
				linked := false
				for _, row := range f.client.taskThreads[first.TaskID] {
					linked = linked || (row.ThreadID == next.ThreadID && row.ParentThreadID == first.ThreadID && row.ConversationID == first.ThreadID)
				}
				if !linked {
					t.Fatal("retry left the original conversation")
				}
				var replay AIAgentTaskActionResponse
				f.post(t, f.base+"/tasks/task-new/threads/"+first.ThreadID+"/messages", CreateAIAgentTaskThreadMessageRequest{Body: body, RequestID: "login-retry"}, http.StatusAccepted, &replay)
				if replay.AssignmentID != next.AssignmentID {
					t.Fatal("replayed reply created another execution")
				}
				poll, err := f.store.PollAgent(t.Context(), agentID, pollReq)
				if err != nil || poll.Assignment == nil || poll.Assignment.ID != next.AssignmentID || poll.Assignment.ResumeSessionID != "" {
					t.Fatal("retry resumed an unusable login session", err)
				}
				if !strings.Contains(poll.Assignment.Prompt, "Adjust the sample widget") || !strings.Contains(poll.Assignment.Prompt, "Continue after signing in.") {
					t.Fatal("fresh retry lost the original or follow-up instruction")
				}
				for _, phase := range []struct {
					state AssignmentState
					kind  string
				}{{AssignmentReady, EventAssignmentReady}, {AssignmentRunning, EventProviderSessionPinned}, {AssignmentCompleted, EventAssignmentCompleted}} {
					f.post(t, "/v1/agents/"+agentID+"/events", AgentEventRequest{AssignmentID: next.AssignmentID, TaskID: first.TaskID, DaemonID: pollReq.DaemonID, DeviceID: pollReq.DeviceID, RuntimeID: pollReq.RuntimeID, State: phase.state, EventType: phase.kind, ProviderSessionID: "signed-in-session"}, http.StatusOK, nil)
				}
				previous, found, err := f.store.LoadAssignmentProjection(t.Context(), first.AssignmentID)
				if err != nil || !found || previous.Assignment.ProviderSessionID != pin || previous.Assignment.State != AssignmentFailed {
					t.Fatal("fresh retry replaced the failed run's history")
				}
				var last AIAgentTaskActionResponse
				f.post(t, f.base+"/tasks/task-new/threads/"+next.ThreadID+"/messages", CreateAIAgentTaskThreadMessageRequest{Body: "Review the result", RequestID: "after-login"}, http.StatusAccepted, &last)
				projection, found, err := f.store.LoadAssignmentProjection(t.Context(), last.AssignmentID)
				if err != nil || !found || projection.Assignment.ResumeSessionID != "signed-in-session" {
					t.Fatal("subsequent reply lost the successful native session")
				}
			})
		}
	}
}

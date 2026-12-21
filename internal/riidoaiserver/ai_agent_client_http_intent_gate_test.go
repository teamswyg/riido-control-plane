package riidoaiserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

func TestHTTPAIAgentAssignmentExecutesWithoutIntentGate(t *testing.T) {
	handler, assignmentStore := newIntentGateHTTPTestServer(t)
	assignReq := httptest.NewRequest(http.MethodPost,
		"/v2/client/workspaces/workspace-dev-riid/ai-agent/tasks/task-copy/agent-assignments",
		strings.NewReader(`{"agent_id":"agent-owned-codex"}`),
	)
	assignReq.Header.Set(aiAgentTokenHeader, "user-token")
	assignResp := httptest.NewRecorder()
	handler.ServeHTTP(assignResp, assignReq)
	if assignResp.Code != http.StatusAccepted {
		t.Fatalf("assign status=%d body=%s", assignResp.Code, assignResp.Body.String())
	}
	var assigned AIAgentTaskActionResponse
	if err := json.Unmarshal(assignResp.Body.Bytes(), &assigned); err != nil {
		t.Fatalf("assign json: %v", err)
	}
	assertDirectAssignmentAction(t, assigned)
	pollStart, err := assignmentStore.PollAgent(t.Context(), assigned.AgentID, intentDialoguePollRequest())
	if err != nil || pollStart.Action != PollStart || pollStart.Assignment == nil {
		t.Fatalf("initial assignment must reach daemon: %+v %v", pollStart, err)
	}
	if !strings.Contains(pollStart.Assignment.Prompt, marketingTaskContextFixture().Document.Content) {
		t.Fatal("initial task document missing")
	}
}

func assertDirectAssignmentAction(t *testing.T, assigned AIAgentTaskActionResponse) {
	t.Helper()
	if assigned.WorkStatus == AgentWorkStatusWaitingForUser || assigned.CommentKind == AgentTaskCommentNeedsInput || assigned.ActiveStream == nil || isIntentGateAssignmentID(assigned.AssignmentID) {
		t.Fatalf("assignment must execute without synthetic intent question: %+v", assigned)
	}
}

func TestHTTPAIAgentAssignmentPreservesRuntimeQuestionInV3History(t *testing.T) {
	for _, endpoint := range []string{"agent-assignments", "assignment"} {
		t.Run(endpoint, func(t *testing.T) {
			assertHTTPAssignmentQuestionHistory(t, endpoint)
		})
	}
}

func assertHTTPAssignmentQuestionHistory(t *testing.T, endpoint string) {
	t.Helper()
	handler := newAssignmentQuestionHTTPTestServer(t)
	const taskPath = "/client/workspaces/workspace-example/ai-agent/tasks/task-brochure"
	var assigned AIAgentTaskActionResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v2"+taskPath+"/"+endpoint,
		AssignAIAgentTaskRequest{AgentID: "agent-editor"}, http.StatusAccepted, &assigned)
	assertDirectAssignmentAction(t, assigned)
	if assigned.TaskID != "task-brochure" || assigned.AgentID != "agent-editor" || assigned.AssignmentID == "" || assigned.ThreadID == "" || assigned.RunID == "" {
		t.Fatalf("assignment identity = %+v", assigned)
	}
	var initial AIAgentTaskThreadHistoryCollectionResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodGet, "/v3"+taskPath+"/threads", nil, http.StatusOK, &initial)
	if len(initial.Threads) != 1 || initial.Threads[0].WorkStatus == AgentWorkStatusWaitingForUser {
		t.Fatalf("assignment created an unexpected question thread: %+v", initial.Threads)
	}
	for _, message := range initial.Threads[0].Messages {
		if message.CommentKind == AgentTaskCommentNeedsInput {
			t.Fatalf("assignment created a synthetic question: %+v", message)
		}
	}
	question := recordAssignmentQuestionHTTPEvents(t, handler, assigned)
	assertAssignmentQuestionHTTPHistory(t, handler, taskPath, assigned, question)
}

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

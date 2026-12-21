package riidoaiserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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

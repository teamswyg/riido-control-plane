package riidoaiserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/teamswyg/riido-contracts/metadatakeys"
	providercatalog "github.com/teamswyg/riido-contracts/provider/catalog"
)

func TestHTTPAIAgentIntentDialogueV3KeepsScenarioTimeline(t *testing.T) {
	handler, aiStore, assignmentStore := newIntentDialogueHTTPTestServer(t)
	root := postIntentDialogueAssignment(t, handler, "agent-owned-codex")
	assertDirectAssignmentAction(t, root)
	assertIntentDialoguePollWork(t, assignmentStore, root)
	recordIntentDialogueRunning(t, assignmentStore, aiStore, root)
	recordIntentDialogueCompleted(t, assignmentStore, aiStore, root, "초기 요청에 따라 카피 초안 3개를 준비했습니다.")

	draft := postIntentDialogueThreadMessage(t, handler, root, "우리 신기능 셀링 포인트 세 가지 반영해서 훅이 강한 카피라이팅 초안 3개만 짜줘.")
	assertIntentDialoguePollWork(t, assignmentStore, draft)
	recordIntentDialogueRunning(t, assignmentStore, aiStore, draft)
	recordThreadProgress(t, aiStore, draft, "생각중…", "본문을 먼저 읽겠습니다.", "파악 완료.")
	recordIntentDialogueCompleted(t, assignmentStore, aiStore, draft, "본문을 모두 읽어보았습니다.\n\nRiido 카피라이팅 3개 대안 비교")

	research := postIntentDialogueThreadMessage(t, handler, draft, "2번째 안이 좋은데 팩트 기반으로 작성하자. 자세한 리서치 후에 팩트인지 아닌지 보고해.")
	assertIntentDialoguePollWork(t, assignmentStore, research)
	recordIntentDialogueRunning(t, assignmentStore, aiStore, research)
	recordThreadProgress(t, aiStore, research, "리서치 진행 중...", "Surfing Google...")
	recordIntentDialogueFailed(t, assignmentStore, aiStore, research, "토큰 이용 한도 초과")

	handoff := postIntentDialogueAssignment(t, handler, "agent-public-openclaw")
	history := getIntentDialogueV3History(t, handler, root.TaskID)
	assertConversationFollowup(t, history, root.ThreadID, draft.ThreadID)
	assertNestedConversationFollowup(t, history, root.ThreadID, draft.ThreadID, research.ThreadID)
	assertConversationReassignment(t, history, root.ThreadID, handoff.ThreadID)
	assertPostLimitHandoffKeepsPriorConversation(t, history, research.ThreadID, handoff.ThreadID)
	assertHTTPDraftReadsBodyBeforeCompletion(t, historyThreadByID(t, history, draft.ThreadID))
	assertDraftCopywritingComplete(t, historyThreadByID(t, history, draft.ThreadID))
	assertFollowupResearchLimit(t, historyThreadByID(t, history, research.ThreadID))
}

func TestHTTPAIAgentAssignmentWithoutInstructionsPreservesRuntimeQuestionInV3History(t *testing.T) {
	handler := newAssignmentQuestionHTTPTestServer(t)
	const taskPath = "/client/workspaces/workspace-example/ai-agent/tasks/task-brochure"
	var assigned AIAgentTaskActionResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v2"+taskPath+"/agent-assignments",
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
		AssignmentID: assigned.AssignmentID, TaskID: assigned.TaskID,
		DaemonID: "daemon-example", DeviceID: "device-example", RuntimeID: "runtime-example",
		State: AssignmentRunning, EventType: EventAssignmentRunning,
		Message: "Reviewing the supplied brochure requirements.",
	}
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v1/agents/agent-editor/events", event, http.StatusOK, nil)

	// The runtime finishes its turn with a specific blocking question.
	const question = "What date should appear on the workshop brochure?"
	event.EventType, event.Message = EventAssignmentStateUpdated, question
	event.Metadata = map[string]string{metadatakeys.AssignmentResultStatus.String(): "needs_input"}
	var recorded AgentEventResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v1/agents/agent-editor/events", event, http.StatusOK, &recorded)
	if recorded.Assignment == nil || recorded.Assignment.State != AssignmentCompleted || recorded.Event.Message != question {
		t.Fatalf("clarification did not finish the runtime turn: %+v", recorded)
	}

	for read := 0; read < 2; read++ {
		var history AIAgentTaskThreadHistoryCollectionResponse
		assignmentQuestionHTTPRequest(t, handler, http.MethodGet, "/v3"+taskPath+"/threads", nil, http.StatusOK, &history)
		if len(history.Threads) != 1 {
			t.Fatalf("read %d: unexpected history threads: %+v", read, history.Threads)
		}
		thread := history.Threads[0]
		if thread.ThreadID != assigned.ThreadID || thread.AssignmentID != assigned.AssignmentID || thread.RunID != assigned.RunID || thread.AgentID != assigned.AgentID || thread.TaskID != assigned.TaskID {
			t.Fatalf("read %d: question moved to another execution: %+v", read, thread)
		}
		if thread.WorkStatus != AgentWorkStatusWaitingForUser || thread.AssignmentState != AgentAssignmentStateWaiting || thread.ActiveStream != nil || history.ActiveStream != nil {
			t.Fatalf("read %d: question is not waiting for a reply: %+v", read, thread)
		}
		questions := 0
		for _, message := range thread.Messages {
			if message.CommentKind != AgentTaskCommentNeedsInput {
				continue
			}
			questions++
			if message.Role != AIAgentTaskThreadMessageRoleAgent || message.Body != question || message.AssignmentID != assigned.AssignmentID || message.RunID != assigned.RunID {
				t.Fatalf("read %d: visible question = %+v", read, message)
			}
		}
		if questions != 1 {
			t.Fatalf("read %d: got %d questions, want one: %+v", read, questions, thread.Messages)
		}
	}
}

func newAssignmentQuestionHTTPTestServer(t *testing.T) http.Handler {
	t.Helper()
	now := time.Now().UTC()
	client := NewDevelopmentAIAgentClientStore()
	client.workspaceID = "workspace-example"
	client.agents = map[string]AgentClientRecord{"agent-editor": {
		AgentID: "agent-editor", OwnerPrincipalID: "reader", WorkspaceID: "workspace-example",
		Name: "Brochure editor", Visibility: AgentVisibilityPrivate,
		RuntimeID: "runtime-example", RuntimeKind: RuntimeKindCodex,
		ModelID: providercatalog.DefaultCodexModelID, WorkStatus: AgentWorkStatusIdle,
	}}
	client.devices = []DeviceRecord{{
		DeviceID: "device-example", OwnerPrincipalID: "reader", DaemonLastSeenAt: now,
		ConnectedWorkspaceIDs: []string{"workspace-example"},
		Runtimes: []RuntimeRecord{{
			RuntimeID: "runtime-example", DeviceID: "device-example", DaemonID: "daemon-example",
			OwnerPrincipalID: "reader", Kind: RuntimeKindCodex,
			Availability: RuntimeAvailabilityOnline, DetectionState: RuntimeDetectionStateDetected,
			LastDetectedAt: now,
			Models:         []RuntimeModelRecord{{ModelID: providercatalog.DefaultCodexModelID, IsDefault: true}},
		}},
	}}
	daemon := DeviceDaemonRecord{
		DeviceID: "device-example", DaemonID: "daemon-example", OwnerPrincipalID: "reader",
		LastSeenAt: now, Availability: DaemonAvailabilityOnline,
	}
	client.daemons = map[string]DeviceDaemonRecord{daemonStorageKey(daemon): daemon}
	client.taskThreads = map[string][]AIAgentTaskThreadRecord{}
	client.events = nil
	assignments := NewStoreWithConfig(StoreConfig{AgentRegistry: client})
	t.Cleanup(assignments.Close)
	authorizer, err := NewStaticTokenAuthorizer([]StaticTokenCredential{{
		PrincipalID: "reader", Token: "example-token",
		Scopes: []string{"ai-agent:*", "agent:agent-editor:poll", "agent:agent-editor:events:write"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return NewServer(ServerConfig{
		AIAgentClient: client, Assignment: assignments, Authorizer: authorizer,
		TaskContext: &assignmentHTTPRequestTaskContextReader{contextSnapshot: AIAgentTaskContext{
			Component: AIAgentTaskContextComponent{ID: "task-brochure", ComponentType: "task", Title: "Draft a workshop brochure"},
			Document:  AIAgentTaskContextDocument{Content: "Prepare a brochure for the spring workshop.", ContentFormat: "text"},
		}},
	}).Handler()
}

func assignmentQuestionHTTPRequest(t *testing.T, handler http.Handler, method, path string, body any, wantStatus int, destination any) {
	t.Helper()
	var encoded []byte
	if body != nil {
		var err error
		encoded, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(encoded))
	req.Header.Set(aiAgentTokenHeader, "example-token")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != wantStatus {
		t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, resp.Code, wantStatus, resp.Body)
	}
	if destination != nil {
		if err := json.Unmarshal(resp.Body.Bytes(), destination); err != nil {
			t.Fatalf("%s %s: decode response: %v", method, path, err)
		}
	}
}

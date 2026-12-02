package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCLIThreadHistoryReturnsAppliedSummaryForCompletedTask(t *testing.T) {
	f := newMembershipNativeScenario(t, "cli-completed-task")
	p := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	action, err := f.client.AssignAIAgentTask(t.Context(), p, f.taskID, AssignAIAgentTaskRequest{AgentID: "agent-owned-codex", AssignmentID: "completed-assignment"})
	if err != nil {
		t.Fatal(err)
	}
	event := TaskEvent{TaskID: f.taskID, AssignmentID: action.AssignmentID, AgentID: action.AgentID, State: AssignmentCompleted, Type: EventAssignmentCompleted, Message: "completed fixture result"}
	if err := f.client.RecordAIAgentAssignmentEvent(t.Context(), action.AgentID, AgentEventRequest{}, event); err != nil {
		t.Fatal(err)
	}

	if candidates := f.client.reconcilableActiveTaskThreadProjectionCandidates(p, f.taskID); len(candidates) != 0 {
		t.Fatalf("completed fixture still requires projection repair for %d threads", len(candidates))
	}

	ops := f.store.operationStore.(*DynamoDBAssignmentOperationStore)
	f.client.externalMessages = ops
	job := externalSessionJob{ID: "job-1", ThreadID: action.ThreadID, TaskID: f.taskID, WorkspaceID: p.WorkspaceID, OwnerID: p.PrincipalID, AssignmentID: action.AssignmentID, ResultMessageID: "msg-1", Summary: "Summary from the completed external session"}
	row, err := ops.externalMessagePut(job, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	creds, err := ops.credentialsProvider.Credentials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := ops.sessionTransaction(t.Context(), creds, row); err != nil {
		t.Fatal(err)
	}
	f.config.CLIThreadReadAuthorizer = authorizationFunc(func(context.Context, string, AuthorizationRequest) (AuthorizationResult, error) {
		return p, nil
	})
	server := NewServer(f.config).Handler()
	req := httptest.NewRequest(http.MethodGet, "/v3/client/workspaces/"+p.WorkspaceID+"/ai-agent/tasks/"+f.taskID+"/threads", nil)
	req.Header.Set("Authorization", "Bearer "+CLIThreadReadTokenPrefix+strings.Repeat("A", 43))
	w := httptest.NewRecorder()
	server.ServeHTTP(w, req)
	var history AIAgentTaskThreadHistoryCollectionResponse
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &history) != nil {
		t.Fatalf("unexpected thread history response: %d", w.Code)
	}
	thread := historyThreadByID(t, history, action.ThreadID)
	count := 0
	for _, msg := range thread.Messages {
		if msg.MessageID == job.ResultMessageID && msg.Body == job.Summary && msg.AuthorPrincipalID == p.PrincipalID {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected the applied summary once, got %d", count)
	}
}

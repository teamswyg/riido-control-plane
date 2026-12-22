package riidoaiserver

import (
	"net/http"
	"testing"
)

func TestCommentLoginRetryRestoresDurableRunAfterPublicationTimeout(t *testing.T) {
	f := newNativeResumeHTTPFixture(t)
	var first AIAgentTaskActionResponse
	f.post(t, f.base+"/tasks/task-new/agent-assignments", AssignAIAgentTaskRequest{AgentID: "agent-owned-codex", RequestID: "initial", Instruction: "Adjust the sample widget."}, http.StatusAccepted, &first)
	poll := PollRequest{DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev"}
	if leased, err := f.store.PollAgent(t.Context(), first.AgentID, poll); err != nil || leased.Assignment == nil {
		t.Fatal("initial run was not claimed", err)
	}
	f.failProviderLogin(t, first, poll, "login-only-session")
	s := NewServer(ServerConfig{Assignment: f.store, AIAgentClient: f.client, TaskContext: f.taskContext})
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	evidence := verifiedCommentDelivery{EventID: "sample-event", CommentID: "sample-reply", RootCommentID: "sample-root", TaskID: first.TaskID, AgentID: first.AgentID, WorkspaceID: principal.WorkspaceID, PrincipalID: principal.PrincipalID, Body: "Continue after signing in.", Context: f.taskContext.contextSnapshot, directConversationID: first.ThreadID}
	request := AssignAIAgentTaskRequest{AgentID: evidence.AgentID, RequestID: "comment:" + evidence.EventID, Instruction: evidence.Body, SourceCommentID: evidence.CommentID, VerifiedTaskContext: &evidence.Context, commentInvocation: newCommentInvocation(evidence)}
	composed, err := s.assignRequestFromAIAgentClientTaskResult(t.Context(), principal, "", evidence.TaskID, request)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.prepareCommentConversation(t.Context(), principal, evidence, &request, &composed.Request, composed.AgentOwnerPrincipalID); err != nil {
		t.Fatal(err)
	}
	if request.parentThreadID != first.ThreadID || composed.Request.ResumeSessionID != "" {
		t.Fatal("login retry did not prepare a fresh linked run")
	}
	// Persist the execution, leaving publication unfinished as after a timeout.
	run, err := f.store.AssignTaskAdditive(t.Context(), evidence.TaskID, composed.Request)
	if err != nil {
		t.Fatal(err)
	}
	if run.ID != taskRequestReceiptKey(principal, evidence.TaskID, request) {
		t.Fatal("durable retry cannot locate the execution by its comment event")
	}
	for range 2 {
		response, found, err := s.restoreDurableCommentPublication(t.Context(), principal, evidence, request)
		if err != nil || !found || response.AssignmentID != run.ID {
			t.Fatalf("publication retry lost the durable run: found=%v err=%v", found, err)
		}
	}
	threads, err := f.client.ListAIAgentTaskThreads(t.Context(), principal, evidence.TaskID)
	if err != nil || len(threads.Threads) != 2 {
		t.Fatal("publication retry duplicated or lost an execution", err)
	}
}

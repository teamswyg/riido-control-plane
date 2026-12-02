package riidoaiserver

import "testing"

func TestCommentPublicationRuntimeRepairPreservesExplicitRemoval(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	evidence := verifiedCommentDelivery{EventID: "event", CommentID: "reply", RootCommentID: "root", TaskID: "task", AgentID: "agent-owned-codex", WorkspaceID: principal.WorkspaceID, PrincipalID: principal.PrincipalID, Body: "review the result"}
	const assignmentID = "asn-runtime-first"
	err := store.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, TaskEvent{
		TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: assignmentID,
		State: AssignmentCompleted, Type: EventAssignmentCompleted, Message: "completed result",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.UnassignAIAgentTask(t.Context(), principal, evidence.TaskID, UnassignAIAgentTaskRequest{AgentID: evidence.AgentID, AssignmentID: assignmentID}); err != nil {
		t.Fatal(err)
	}
	request := AssignAIAgentTaskRequest{AgentID: evidence.AgentID, AssignmentID: assignmentID, RequestID: "comment:event", Instruction: evidence.Body, SourceCommentID: evidence.CommentID, conversationID: "comment:root", commentInvocation: newCommentInvocation(evidence)}
	for range 2 {
		if _, err := store.CreateAIAgentTaskAgentAssignment(t.Context(), principal, evidence.TaskID, request); err != nil {
			t.Fatal(err)
		}
	}
	threads, err := store.ListAIAgentTaskThreads(t.Context(), principal, evidence.TaskID)
	if err != nil || len(threads.Threads) != 1 || len(threads.AssignedAgentIDs) != 0 {
		t.Fatalf("publication retry restored removed membership: %+v %v", threads, err)
	}
	thread := threads.Threads[0]
	if thread.AssignmentState != AgentAssignmentStateCompleted || thread.ResultMessage != "completed result" || thread.ConversationID != "comment:root" || thread.SourceCommentID != "reply" {
		t.Fatalf("publication retry changed completed execution: %+v", thread)
	}
}

func TestCommentPublicationRuntimeRepairAdoptsVerifiedLegacyConversation(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	legacy, err := store.CreateAIAgentTaskAgentAssignment(t.Context(), principal, "task", AssignAIAgentTaskRequest{AgentID: "agent-owned-codex", SourceCommentID: "root"})
	if err != nil {
		t.Fatal(err)
	}
	evidence := verifiedCommentDelivery{EventID: "event", CommentID: "reply", RootCommentID: "root", TaskID: "task", AgentID: "agent-public-openclaw", WorkspaceID: principal.WorkspaceID, PrincipalID: principal.PrincipalID, Body: "review the result"}
	for _, event := range []TaskEvent{
		{TaskID: "task", AgentID: legacy.AgentID, AssignmentID: legacy.AssignmentID, State: AssignmentCompleted, Type: EventAssignmentCompleted, Message: "legacy result"},
		{TaskID: "task", AgentID: evidence.AgentID, AssignmentID: "asn-runtime-first", State: AssignmentCompleted, Type: EventAssignmentCompleted, Message: "runtime result"},
	} {
		if err := store.RecordAIAgentAssignmentEvent(t.Context(), event.AgentID, AgentEventRequest{}, event); err != nil {
			t.Fatal(err)
		}
	}
	request := AssignAIAgentTaskRequest{AgentID: evidence.AgentID, AssignmentID: "asn-runtime-first", RequestID: "comment:event", Instruction: evidence.Body, SourceCommentID: evidence.CommentID, commentInvocation: newCommentInvocation(evidence)}
	server := Server{aiAgent: store}
	if err := server.prepareCommentConversation(t.Context(), principal, evidence, &request, &AssignRequest{}, principal.PrincipalID); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateAIAgentTaskAgentAssignment(t.Context(), principal, evidence.TaskID, request); err != nil {
		t.Fatal(err)
	}
	threads, err := store.ListAIAgentTaskThreads(t.Context(), principal, evidence.TaskID)
	if err != nil || len(threads.Threads) != 2 {
		t.Fatalf("comment executions: %+v %v", threads, err)
	}
	for _, thread := range threads.Threads {
		if thread.ConversationID != "comment:root" {
			t.Fatalf("successful publication left verified legacy execution outside conversation: %s %s", thread.ThreadID, thread.ConversationID)
		}
	}
}

package riidoaiserver

import "testing"

func TestCommentPublicationRetryRestoresConversationAfterRuntimeEvent(t *testing.T) {
	for _, state := range []string{"running", "completed", "cancelled"} {
		t.Run(state, func(t *testing.T) { checkCommentPublicationTimeoutRetry(t, state, true, true) })
		// Switched off, an old replica's behavior: the retry repairs the thread.
		t.Run(state+"/early_link_off", func(t *testing.T) { checkCommentPublicationTimeoutRetry(t, state, true, false) })
	}
}

func projectCommentPublicationRuntimeEvent(t *testing.T, client *PersistentAIAgentClientStore, evidence verifiedCommentDelivery, assignmentID, state string, earlyLink bool) AIAgentTaskThreadRecord {
	t.Helper()
	eventType := EventAssignmentRunning
	switch state {
	case "completed":
		eventType = EventAssignmentCompleted
	case "cancelled":
		eventType = EventAssignmentCancelled
	}
	err := client.RecordAIAgentAssignmentEvent(t.Context(), evidence.AgentID, AgentEventRequest{}, TaskEvent{
		TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: assignmentID,
		Type: eventType, State: AssignmentState(state), Message: "runtime result before publication retry",
	})
	if err != nil {
		t.Fatal(err)
	}
	threads, err := client.ListAIAgentTaskThreads(t.Context(), AuthorizationResult{PrincipalID: "user-1", WorkspaceID: evidence.WorkspaceID}, evidence.TaskID)
	if err != nil || len(threads.Threads) != 1 {
		t.Fatalf("runtime projection: %+v %v", threads, err)
	}
	// With early linking on, a runtime event that wins the race lands inside the
	// comment at once; off, it stays outside until the publication retry.
	thread := threads.Threads[0]
	if linked := thread.ConversationID == "comment:root" && thread.SourceCommentID == evidence.CommentID && thread.SourceMessageID == evidence.CommentID; linked != earlyLink {
		t.Fatalf("runtime event before publication placed the execution wrongly (early link %v): %+v", earlyLink, thread)
	}
	return thread
}

func assertCommentPublicationRuntimePreserved(t *testing.T, runtimeThread, thread AIAgentTaskThreadRecord) {
	t.Helper()
	if thread.ThreadID != runtimeThread.ThreadID || thread.RunID != runtimeThread.RunID ||
		thread.ResultMessage != runtimeThread.ResultMessage || thread.Message != runtimeThread.Message ||
		!thread.StartedAt.Equal(runtimeThread.StartedAt) || !thread.CompletedAt.Equal(runtimeThread.CompletedAt) {
		t.Fatalf("retry replaced existing runtime result or timing: before=%+v after=%+v", runtimeThread, thread)
	}
}

func assertCommentPublicationRetryThreads(t *testing.T, client *PersistentAIAgentClientStore, evidence verifiedCommentDelivery, projectRuntimeEvent bool, runtimeThread AIAgentTaskThreadRecord) {
	t.Helper()
	threads, err := client.ListAIAgentTaskThreads(t.Context(), AuthorizationResult{PrincipalID: "user-1", WorkspaceID: evidence.WorkspaceID}, evidence.TaskID)
	if err != nil || len(threads.Threads) != 1 || threads.Threads[0].ConversationID != "comment:root" {
		t.Fatalf("retry duplicated or moved conversation: %+v %v", threads, err)
	}
	thread := threads.Threads[0]
	if thread.SourceCommentID != evidence.CommentID || thread.SourceMessageID != evidence.CommentID {
		t.Fatalf("retry lost source identity: %+v", thread)
	}
	if projectRuntimeEvent {
		assertCommentPublicationRuntimePreserved(t, runtimeThread, thread)
	}
	assertCommentPublicationCompletedOnce(t, client, thread, evidence.CommentID)
}

func TestCommentEventRepairsBeforeOutboxRetry(t *testing.T) {
	for _, state := range []string{"running", "completed"} {
		t.Run(state, func(t *testing.T) { checkMissingCommentPublication(t, true, state) })
	}
}

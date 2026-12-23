package riidoaiserver

import "testing"

func TestCommentPublicationRetryRestoresConversationAfterRuntimeEvent(t *testing.T) {
	for _, state := range []string{"running", "completed", "cancelled"} {
		t.Run(state, func(t *testing.T) { checkCommentPublicationTimeoutRetry(t, state, true) })
	}
}

func projectCommentPublicationRuntimeEvent(t *testing.T, client *PersistentAIAgentClientStore, evidence verifiedCommentDelivery, assignmentID, state string) AIAgentTaskThreadRecord {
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
	return threads.Threads[0]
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
}

func TestCommentEventRepairsBeforeOutboxRetry(t *testing.T) {
	for _, state := range []string{"running", "completed"} {
		t.Run(state, func(t *testing.T) { checkMissingCommentPublication(t, true, state) })
	}
}

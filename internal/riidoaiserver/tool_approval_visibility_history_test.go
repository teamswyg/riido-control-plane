package riidoaiserver

import "testing"

func assertToolApprovalHistoryAndStream(t *testing.T, store *DevelopmentAIAgentClientStore, principal AuthorizationResult, event TaskEvent, thread AIAgentTaskThreadRecord, want string) {
	t.Helper()
	history, err := store.ListAIAgentTaskThreadHistory(t.Context(), principal, event.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(history.Threads) != 1 {
		t.Fatalf("live confirmation threads = %+v", history.Threads)
	}
	current := history.Threads[0]
	if current.WorkStatus != AgentWorkStatusWaitingForUser || current.AssignmentState != AgentAssignmentStateRunning ||
		current.ConfirmationReason != string(event.ConfirmationReason) || current.ActiveStream == nil {
		t.Fatalf("live confirmation history = %+v", current)
	}
	if len(current.Messages) != 1 {
		t.Fatalf("live confirmation messages = %+v", current.Messages)
	}
	question := current.Messages[0]
	if question.Role != AIAgentTaskThreadMessageRoleAgent || question.CommentKind != AgentTaskCommentRuntimeProgress ||
		question.Body != want || question.AssignmentID != event.AssignmentID || question.RunID != thread.RunID || question.ResultMessage != "" {
		t.Fatalf("visible confirmation question = %+v", question)
	}
	for _, entry := range store.events {
		if entry.EventType != AgentClientEventWorkStatusChanged {
			continue
		}
		status := entry.Payload.(AgentWorkStatusChangedEvent)
		if status.TaskID != event.TaskID || status.ThreadID != thread.ThreadID {
			continue
		}
		if status.WorkStatus != AgentWorkStatusWaitingForUser || status.AssignmentID != event.AssignmentID || status.RunID != thread.RunID || status.ConfirmationReason != string(event.ConfirmationReason) {
			t.Fatalf("approval stream status = %+v", status)
		}
		return
	}
	t.Fatal("approval status was not published")
}

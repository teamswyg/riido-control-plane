package riidoaiserver

import "testing"

func assertToolApprovalProgressHistory(t *testing.T, store *DevelopmentAIAgentClientStore, principal AuthorizationResult, waiting TaskEvent, thread AIAgentTaskThreadRecord, want string, batch bool) {
	t.Helper()
	history, err := store.ListAIAgentTaskThreadHistory(t.Context(), principal, waiting.TaskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(history.Threads) != 1 {
		t.Fatalf("unexpected confirmation history: %+v", history.Threads)
	}
	current := history.Threads[0]
	if current.WorkStatus != AgentWorkStatusWaitingForUser || current.ConfirmationReason != string(waiting.ConfirmationReason) || current.ActiveStream == nil {
		t.Fatalf("background progress cleared waiting state: %+v", current)
	}
	questions, progressLines := 0, 0
	for _, message := range current.Messages {
		if message.Role == AIAgentTaskThreadMessageRoleProgress {
			progressLines++
		}
		if message.Role != AIAgentTaskThreadMessageRoleAgent {
			continue
		}
		questions++
		if message.Body != want || message.AssignmentID != waiting.AssignmentID || message.RunID != thread.RunID || message.ResultMessage != "" {
			t.Fatalf("background progress replaced the pending question: %+v", message)
		}
	}
	wantProgress := 1
	if batch {
		wantProgress = 2
	}
	if questions != 1 || progressLines != wantProgress {
		t.Fatalf("question or background progress missing: %+v", current.Messages)
	}
}

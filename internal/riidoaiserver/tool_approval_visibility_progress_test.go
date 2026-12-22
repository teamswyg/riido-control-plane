package riidoaiserver

import "testing"

func assertToolApprovalQuestionSurvivesProgress(t *testing.T, store *DevelopmentAIAgentClientStore, principal AuthorizationResult, waiting TaskEvent, thread AIAgentTaskThreadRecord, want string) {
	t.Helper()
	for index, eventType := range []string{EventProviderLog, EventProviderWarning, EventProviderError, EventProviderSessionPinned} {
		background := waiting
		background.EventID, background.Seq = eventType, int64(index+2)
		background.Type, background.Message = eventType, "Background runtime status."
		if err := store.RecordAIAgentAssignmentEvent(t.Context(), waiting.AgentID, AgentEventRequest{}, background); err != nil {
			t.Fatal(err)
		}
		assertToolApprovalHistoryAndStream(t, store, principal, waiting, thread, want)
	}
	for _, batch := range []bool{false, true} {
		if batch {
			_, err := store.RecordAIAgentThreadProgress(t.Context(), waiting.AgentID, AgentThreadProgressBatchRequest{
				TaskID:       waiting.TaskID,
				AssignmentID: waiting.AssignmentID,
				ThreadID:     thread.ThreadID,
				RunID:        thread.RunID,
				Lines:        []AgentThreadProgressLine{{Seq: 7, Message: "Background reference lookup finished."}},
			})
			if err != nil {
				t.Fatal(err)
			}
		} else {
			progress := waiting
			progress.EventID, progress.Seq = "background-event", 6
			progress.Type = EventRiidoLog
			progress.Message = "Background reference lookup started."
			if err := store.RecordAIAgentAssignmentEvent(t.Context(), waiting.AgentID, AgentEventRequest{}, progress); err != nil {
				t.Fatal(err)
			}
		}
		assertToolApprovalProgressHistory(t, store, principal, waiting, thread, want, batch)
	}
	resumed := waiting
	resumed.EventID, resumed.Seq = "resumed-event", 8
	resumed.Type, resumed.ConfirmationReason = EventAssignmentRunning, ""
	resumed.Message = "Execution resumed after the reply."
	if err := store.RecordAIAgentAssignmentEvent(t.Context(), waiting.AgentID, AgentEventRequest{}, resumed); err != nil {
		t.Fatal(err)
	}
	resumed.EventID, resumed.Seq = "resumed-progress-event", 9
	resumed.Type, resumed.Message = EventRiidoLog, "Preparing the brochure draft."
	if err := store.RecordAIAgentAssignmentEvent(t.Context(), waiting.AgentID, AgentEventRequest{}, resumed); err != nil {
		t.Fatal(err)
	}
	current := store.taskThreads[waiting.TaskID][0]
	if current.WorkStatus != AgentWorkStatusRunning || current.ConfirmationReason != "" || current.Message != resumed.Message {
		t.Fatalf("resumed execution did not restore progress updates: %+v", current)
	}
}

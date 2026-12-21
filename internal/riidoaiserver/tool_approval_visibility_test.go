package riidoaiserver

import (
	"testing"
	"time"

	assignmentcontract "github.com/teamswyg/riido-contracts/assignment"
)

func TestToolApprovalQuestionReplacesPreviousRunMessage(t *testing.T) {
	for _, tc := range []struct {
		name           string
		reason         assignmentcontract.ConfirmationReason
		question, want string
	}{
		{name: "approval", reason: assignmentcontract.ConfirmationApprovalRequired, question: "Allow Riido to update this task body?", want: "Allow Riido to update this task body?"},
		{name: "answer", reason: assignmentcontract.ConfirmationAnswerRequired, question: "Which task should I update?", want: "Which task should I update?"},
		{name: "empty", reason: assignmentcontract.ConfirmationApprovalRequired, want: "previous result"},
		{name: "blank approval", reason: assignmentcontract.ConfirmationApprovalRequired, question: " \n\t ", want: "previous result"},
		{name: "blank answer", reason: assignmentcontract.ConfirmationAnswerRequired, question: " \n\t ", want: "previous result"},
		{name: "padded answer", reason: assignmentcontract.ConfirmationAnswerRequired, question: " \nWhich date should appear on the brochure?\t ", want: "Which date should appear on the brochure?"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := NewDevelopmentAIAgentClientStore()
			store.agents["agent"] = AgentClientRecord{AgentID: "agent", OwnerPrincipalID: "viewer", WorkspaceID: "workspace", Visibility: AgentVisibilityPublic}
			store.taskThreads["task"] = []AIAgentTaskThreadRecord{{
				ThreadID: "thread", TaskID: "task", AgentID: "agent", AssignmentID: "assignment", RunID: "run",
				WorkStatus: AgentWorkStatusRunning, AssignmentState: AgentAssignmentStateRunning, Message: "previous result",
			}}
			principal := AuthorizationResult{PrincipalID: "viewer", WorkspaceID: "workspace"}
			if _, err := store.ListAIAgentTaskThreadHistory(t.Context(), principal, "task"); err != nil {
				t.Fatal(err)
			}
			event := TaskEvent{
				EventID: "approval-event", Seq: 1, TaskID: "task",
				AssignmentID: "assignment", AgentID: "agent",
				WorkspaceID: "workspace", CreatedBy: "viewer",
				State: AssignmentRunning, Type: assignmentcontract.EventAssignmentWaitingForUser,
				ConfirmationReason: tc.reason,
				Message:            tc.question, At: time.Now().UTC(),
			}
			if err := store.RecordAIAgentAssignmentEvent(t.Context(), "agent", AgentEventRequest{}, event); err != nil {
				t.Fatal(err)
			}
			thread := store.taskThreads["task"][0]
			if thread.Message != tc.want {
				t.Fatalf("approval question = %q, want %q", thread.Message, tc.want)
			}
			if thread.WorkStatus != AgentWorkStatusWaitingForUser || thread.ConfirmationReason != string(tc.reason) {
				t.Fatalf("approval did not enable the waiting reply state: %+v", thread)
			}
			if thread.ResultMessage != "" {
				t.Fatal("approval question became a terminal result")
			}
			history, err := store.ListAIAgentTaskThreads(t.Context(), principal, "task")
			if err != nil {
				t.Fatal(err)
			}
			if len(history.Threads) != 1 || history.Threads[0].Message != tc.want ||
				history.Threads[0].WorkStatus != AgentWorkStatusWaitingForUser {
				t.Fatalf("refreshed approval history = %+v", history.Threads)
			}
			assertToolApprovalHistoryAndStream(t, store, principal, event, thread, tc.want)
			assertToolApprovalQuestionSurvivesProgress(t, store, principal, event, thread, tc.want)
		})
	}
}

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

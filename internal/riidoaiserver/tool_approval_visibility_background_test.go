package riidoaiserver

import (
	"testing"
	"time"

	assignmentcontract "github.com/teamswyg/riido-contracts/assignment"
)

func TestToolApprovalQuestionSurvivesBackgroundEvents(t *testing.T) {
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
			store.taskThreads["task"] = []AIAgentTaskThreadRecord{
				{
					ThreadID: "thread", TaskID: "task", AgentID: "agent", AssignmentID: "assignment", RunID: "run",
					WorkStatus: AgentWorkStatusRunning, AssignmentState: AgentAssignmentStateRunning, Message: "previous result",
				},
			}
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

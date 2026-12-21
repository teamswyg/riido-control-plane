package riidoaiserver

import (
	"net/http"
	"testing"

	assignmentcontract "github.com/teamswyg/riido-contracts/assignment"
)

func assertAssignmentQuestionHTTPHistory(t *testing.T, handler http.Handler, taskPath string, assigned AIAgentTaskActionResponse, question string, reason assignmentcontract.ConfirmationReason) {
	t.Helper()
	wantState, wantKind := AgentAssignmentStateWaiting, AgentTaskCommentNeedsInput
	if reason.Valid() {
		wantState, wantKind = AgentAssignmentStateRunning, AgentTaskCommentRuntimeProgress
	}
	var questionMessageID string
	for read := 0; read < 2; read++ {
		var history AIAgentTaskThreadHistoryCollectionResponse
		assignmentQuestionHTTPRequest(t, handler, http.MethodGet, "/v3"+taskPath+"/threads", nil, http.StatusOK, &history)
		if len(history.Threads) != 1 {
			t.Fatalf("read %d: unexpected history threads: %+v", read, history.Threads)
		}
		thread := history.Threads[0]
		if thread.ThreadID != assigned.ThreadID || thread.AssignmentID != assigned.AssignmentID || thread.RunID != assigned.RunID || thread.AgentID != assigned.AgentID || thread.TaskID != assigned.TaskID {
			t.Fatalf("read %d: question moved to another execution: %+v", read, thread)
		}
		if thread.WorkStatus != AgentWorkStatusWaitingForUser || thread.AssignmentState != wantState || thread.ConfirmationReason != string(reason) ||
			(thread.ActiveStream != nil) != reason.Valid() || (history.ActiveStream != nil) != reason.Valid() {
			t.Fatalf("read %d: question is not waiting for a reply: %+v", read, thread)
		}
		questions := 0
		for _, message := range thread.Messages {
			if message.CommentKind != wantKind {
				continue
			}
			questions++
			if message.Role != AIAgentTaskThreadMessageRoleAgent || message.Body != question || message.AssignmentID != assigned.AssignmentID || message.RunID != assigned.RunID {
				t.Fatalf("read %d: visible question = %+v", read, message)
			}
			if message.MessageID == "" || (read > 0 && message.MessageID != questionMessageID) {
				t.Fatalf("read %d: question identity changed: %+v", read, message)
			}
			questionMessageID = message.MessageID
		}
		if questions != 1 {
			t.Fatalf("read %d: got %d questions, want one: %+v", read, questions, thread.Messages)
		}
	}
}

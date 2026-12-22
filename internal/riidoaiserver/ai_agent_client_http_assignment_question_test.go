package riidoaiserver

import (
	"net/http"
	"testing"

	assignmentcontract "github.com/teamswyg/riido-contracts/assignment"
)

func TestHTTPAIAgentAssignmentPreservesRuntimeQuestionInV3History(t *testing.T) {
	for _, endpoint := range []string{"agent-assignments", "assignment"} {
		t.Run(endpoint, func(t *testing.T) {
			for _, tc := range []struct {
				name   string
				reason assignmentcontract.ConfirmationReason
			}{
				{name: "needs_input"},
				{name: "answer_required", reason: assignmentcontract.ConfirmationAnswerRequired},
				{name: "approval_required", reason: assignmentcontract.ConfirmationApprovalRequired},
			} {
				t.Run(tc.name, func(t *testing.T) {
					assertHTTPAssignmentQuestion(t, endpoint, tc.reason)
				})
			}
		})
	}
}

func assertHTTPAssignmentQuestion(t *testing.T, endpoint string, reason assignmentcontract.ConfirmationReason) {
	t.Helper()
	handler := newAssignmentQuestionHTTPTestServer(t)
	const taskPath = "/client/workspaces/workspace-example/ai-agent/tasks/task-brochure"
	var assigned AIAgentTaskActionResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodPost, "/v2"+taskPath+"/"+endpoint,
		AssignAIAgentTaskRequest{AgentID: "agent-editor"}, http.StatusAccepted, &assigned)
	assertDirectAssignmentAction(t, assigned)
	if assigned.TaskID != "task-brochure" || assigned.AgentID != "agent-editor" || assigned.AssignmentID == "" || assigned.ThreadID == "" || assigned.RunID == "" {
		t.Fatalf("assignment identity = %+v", assigned)
	}
	var initial AIAgentTaskThreadHistoryCollectionResponse
	assignmentQuestionHTTPRequest(t, handler, http.MethodGet, "/v3"+taskPath+"/threads", nil, http.StatusOK, &initial)
	if len(initial.Threads) != 1 || initial.Threads[0].WorkStatus == AgentWorkStatusWaitingForUser {
		t.Fatalf("assignment created an unexpected question thread: %+v", initial.Threads)
	}
	for _, message := range initial.Threads[0].Messages {
		if message.CommentKind == AgentTaskCommentNeedsInput {
			t.Fatalf("assignment created a synthetic question: %+v", message)
		}
	}
	question := recordAssignmentQuestionHTTPEvents(t, handler, assigned, reason)
	assertAssignmentQuestionHTTPHistory(t, handler, taskPath, assigned, question, reason)
}

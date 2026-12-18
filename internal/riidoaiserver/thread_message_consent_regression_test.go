package riidoaiserver

import (
	"net/http"
	"reflect"
	"strings"
	"testing"
)

func TestHTTPCompletedThreadConsentStartsFollowupAndPreservesResult(t *testing.T) {
	for _, body := range []string{"승인할게", "<p>승인해 주세요.</p>", "진행해줘", "실행해줘", "go ahead"} {
		t.Run(body, func(t *testing.T) {
			f := newNativeResumeHTTPFixture(t)
			first := f.finishFirst(t, AssignmentCompleted)
			before := consentThreadRecord(t, f, first.ThreadID)
			var next AIAgentTaskActionResponse
			f.post(t, f.base+"/tasks/task-new/threads/"+first.ThreadID+"/messages", CreateAIAgentTaskThreadMessageRequest{Body: body, RequestID: "consent-followup"}, http.StatusAccepted, &next)
			if next.AssignmentID == first.AssignmentID || next.ThreadID == first.ThreadID || next.AssignmentState != AgentAssignmentStateQueued {
				t.Fatalf("consent did not create a normal followup: first=%+v next=%+v", first, next)
			}
			if after := consentThreadRecord(t, f, first.ThreadID); !reflect.DeepEqual(before, after) {
				t.Fatalf("consent overwrote the completed run: before=%+v after=%+v", before, after)
			}
			projection, found, err := f.store.LoadAssignmentProjection(t.Context(), first.AssignmentID)
			if err != nil || !found || projection.Assignment.State != AssignmentCompleted {
				t.Fatalf("completed assignment changed: %+v %v", projection, err)
			}
			poll, err := f.store.PollAgent(t.Context(), first.AgentID, PollRequest{DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev"})
			if err != nil || poll.Assignment == nil || poll.Assignment.ID != next.AssignmentID || poll.Assignment.ResumeSessionID != "native-http-session" || !strings.Contains(poll.Assignment.Prompt, readableTaskContextHTML(body)) {
				t.Fatalf("consent was not delivered in the authorized native session: %+v %v", poll, err)
			}
			approvals, err := f.store.ListTaskToolApprovals(t.Context(), first.TaskID)
			if err != nil || len(approvals) != 0 {
				t.Fatalf("ordinary consent manufactured a tool decision: %+v %v", approvals, err)
			}
		})
	}
}

func TestHTTPStaleToolDecisionPreservesCompletedRun(t *testing.T) {
	for _, body := range []string{"APPROVE THIS TOOL REQUEST ONLY.", "거절합니다", "deny"} {
		t.Run(body, func(t *testing.T) {
			f := newNativeResumeHTTPFixture(t)
			first := f.finishFirst(t, AssignmentCompleted)
			before := consentThreadRecord(t, f, first.ThreadID)
			f.post(t, f.base+"/tasks/task-new/threads/"+first.ThreadID+"/messages", CreateAIAgentTaskThreadMessageRequest{Body: body}, http.StatusBadRequest, nil)
			if after := consentThreadRecord(t, f, first.ThreadID); !reflect.DeepEqual(before, after) {
				t.Fatalf("stale decision rewrote completed thread: before=%+v after=%+v", before, after)
			}
			threads, err := f.client.ListAIAgentTaskThreads(t.Context(), consentPrincipal(), first.TaskID)
			if err != nil || len(threads.Threads) != 1 {
				t.Fatalf("stale tool decision created another run: %+v %v", threads, err)
			}
			poll, err := f.store.PollAgent(t.Context(), first.AgentID, PollRequest{DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev"})
			if err != nil || poll.Action != PollNone || poll.Assignment != nil {
				t.Fatalf("stale tool decision dispatched new work: %+v %v", poll, err)
			}
		})
	}
}

func TestHTTPProgressConsentApprovesCurrentPendingTool(t *testing.T) {
	assertHTTPThreadMessageApprovesPendingToolApproval(t, "승인할게")
}

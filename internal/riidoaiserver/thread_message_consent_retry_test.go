package riidoaiserver

import (
	"net/http"
	"reflect"
	"testing"
)

func TestHTTPThreadMessageConsentRetryDoesNotApproveLaterTool(t *testing.T) {
	f := newNativeResumeHTTPFixture(t)
	first := f.finishFirst(t, AssignmentCompleted)
	var active AIAgentTaskActionResponse
	f.post(t, f.base+"/tasks/task-new/threads/"+first.ThreadID+"/messages", CreateAIAgentTaskThreadMessageRequest{Body: "Continue working", RequestID: "next-run"}, http.StatusAccepted, &active)
	_, err := f.store.PollAgent(t.Context(), active.AgentID, PollRequest{DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev"})
	if err != nil {
		t.Fatal(err)
	}
	for _, phase := range []struct {
		state AssignmentState
		kind  string
	}{{AssignmentReady, EventAssignmentReady}, {AssignmentRunning, EventProviderSessionPinned}} {
		f.post(t, "/v1/agents/"+active.AgentID+"/events", AgentEventRequest{AssignmentID: active.AssignmentID, TaskID: first.TaskID, DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev", State: phase.state, EventType: phase.kind, ProviderSessionID: "native-http-session"}, http.StatusOK, nil)
	}
	path := f.base + "/tasks/task-new/threads/" + active.ThreadID + "/messages"
	req := CreateAIAgentTaskThreadMessageRequest{Body: "승인할게", RequestID: "consent-before-tool"}
	var accepted AIAgentTaskActionResponse
	f.post(t, path, req, http.StatusAccepted, &accepted)
	_, err = f.store.CreateToolApproval(t.Context(), active.AgentID, ToolApprovalRequest{ApprovalID: "later-tool", AssignmentID: active.AssignmentID, TaskID: first.TaskID, ToolID: "tool-1", ToolKind: "patch_apply", ToolName: "apply_patch", Reason: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	var replay AIAgentTaskActionResponse
	f.post(t, path, req, http.StatusAccepted, &replay)
	if !reflect.DeepEqual(accepted, replay) {
		t.Fatalf("consent retry was reinterpreted as a new decision: accepted=%+v replay=%+v", accepted, replay)
	}
	approvals, err := f.store.ListTaskToolApprovals(t.Context(), first.TaskID)
	if err != nil || len(approvals) != 1 || approvals[0].Status != ApprovalPending {
		t.Fatalf("old progress consent approved a later tool request: %+v %v", approvals, err)
	}
}

package riidoaiserver

import "testing"

func TestCLIAgentWaitingReplyKeepsOnlyLatestRunWritable(t *testing.T) {
	f := newDirectCallFixture(t, "agent-assignments", false)
	in := cliAgentExecution{WorkspaceID: f.evidence.WorkspaceID, TeamID: f.evidence.Context.TeamID, TaskID: f.evidence.TaskID, AgentID: "agent-owned-codex", Action: "agent-start", Key: "initial", Message: "Inspect the test fixture"}
	auth := &cliAgentAuthority{target: in.target()}
	f.s.config.SessionWriteAuthorizer = auth
	call := cliAgentCaller(t, f)
	first := call(in, 202)
	ctx := t.Context()
	store := f.assignments.Store
	poll, err := store.PollAgent(ctx, in.AgentID, PollRequest{DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev"})
	if err != nil || poll.Assignment == nil || poll.Assignment.ID != first.AssignmentID {
		t.Fatalf("poll %v %v", poll.Action, err)
	}
	req := AgentEventRequest{TaskID: in.TaskID, AssignmentID: first.AssignmentID, DaemonID: "daemon-dev-macbook", DeviceID: "device-dev-macbook", RuntimeID: "runtime-codex-dev", State: AssignmentReady, EventType: EventAssignmentReady}
	record := func() {
		event, err := store.RecordAgentEvent(ctx, in.AgentID, req)
		if err != nil {
			t.Fatal(err)
		}
		if err = f.client.RecordAIAgentAssignmentEvent(ctx, in.AgentID, req, event.Event); err != nil {
			t.Fatal(err)
		}
	}
	record()
	req.State, req.EventType, req.ProviderSessionID = AssignmentRunning, EventProviderSessionPinned, "native-personal-cli"
	record()
	req.State, req.EventType, req.Message = AssignmentCompleted, EventAssignmentCompleted, "Which directory?"
	req.Metadata = map[string]string{"assignment_result_status": "needs_input"}
	record()
	for _, thread := range f.threads(t) {
		if thread.AgentID == in.AgentID {
			if thread.AssignmentState != AgentAssignmentStateWaiting || thread.WorkStatus != AgentWorkStatusWaitingForUser {
				t.Fatal("agent did not request input")
			}
		}
	}
	in.Action, in.ThreadID, in.AssignmentID, in.RunID = "agent-send", first.ThreadID, first.AssignmentID, first.RunID
	in.Key, in.Message = "follow-up", "Review the test directory"
	auth.target = in.target()
	next := call(in, 202)
	if next.RunID == first.RunID || next.ThreadID == first.ThreadID || next.AssignmentID == first.AssignmentID || len(f.threads(t)) != 3 {
		t.Fatal("expected a single follow-up execution")
	}
	// A response may be lost after publication. The first key still recovers its receipt.
	if got := call(in, 202); got.AssignmentID != next.AssignmentID || got.RunID != next.RunID || got.ThreadID != next.ThreadID {
		t.Fatal("retry lost the original reply")
	}
	changed := in
	changed.Message = "Check the deployment too"
	auth.target = changed.target()
	call(changed, 409)
	auth.target = in.target()
	auth.calls, auth.revoke = 0, true
	call(in, 403)
	auth.revoke = false
	in.Key = "other"
	auth.target = in.target()
	call(in, 409)
	in.Action, in.Key, in.Message = "agent-stop", "stop-old", ""
	auth.target = in.target()
	call(in, 409)
	if len(f.threads(t)) != 3 {
		t.Fatal("stale request created a new execution")
	}
	in.ThreadID, in.AssignmentID, in.RunID, in.Key = next.ThreadID, next.AssignmentID, next.RunID, "stop-current"
	auth.target = in.target()
	if got := call(in, 202); got.RunID != next.RunID || got.AssignmentID != next.AssignmentID {
		t.Fatal("wrong run stopped")
	}
	call(in, 202)
}

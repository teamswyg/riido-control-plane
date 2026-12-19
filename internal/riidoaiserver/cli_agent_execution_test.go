package riidoaiserver

import "testing"

func TestCLIAgentExecution(t *testing.T) {
	f := newDirectCallFixture(t, "agent-assignments", false)
	in := cliAgentExecution{WorkspaceID: f.evidence.WorkspaceID, TeamID: f.evidence.Context.TeamID, TaskID: f.evidence.TaskID, AgentID: "agent-owned-codex", Action: "agent-start", Key: "create-one", Message: "Inspect the test fixture"}
	auth := &cliAgentAuthority{target: in.target()}
	f.s.config.SessionWriteAuthorizer = auth
	call := cliAgentCaller(t, f)
	changed := in
	changed.Message += "!"
	call(changed, 403)
	auth.calls = 0
	auth.revoke = true
	call(in, 403)
	if len(f.threads(t)) != 1 {
		t.Fatal("revoked request published")
	}
	auth.revoke = false
	f.status = 403
	call(in, 403)
	f.status = 200
	first := call(in, 202)
	if first.ThreadID == "" || first.RunID == "" || first.AssignmentID == "" || first != call(in, 202) || len(f.threads(t)) != 2 {
		t.Fatalf("invalid receipt or non-idempotent start: %+v", first)
	}
	auth.target = changed.target()
	call(changed, 409)
	auth.target = in.target()
	if first != call(in, 202) {
		t.Fatal("conflict changed the original request")
	}
	in.Key = "duplicate"
	auth.target = in.target()
	call(in, 409)
	in.ThreadID, in.AssignmentID, in.RunID = first.ThreadID, first.AssignmentID, first.RunID
	in.Action = "agent-send"
	in.Message = mentionHTML("agent-public-openclaw")
	auth.target = in.target()
	call(in, 403)
	in.Message = "Follow up on this task"
	in.Key = "reply"
	auth.target = in.target()
	reply := call(in, 202)
	if reply != call(in, 202) {
		t.Fatal("retry created a different reply")
	}
	changed = in
	changed.Message += "!"
	auth.target = changed.target()
	call(changed, 409)
	sent := in
	in.Action = "agent-stop"
	in.Key = "stop"
	in.Message = ""
	in.ThreadID, in.AssignmentID, in.RunID = reply.ThreadID, reply.AssignmentID, "replaced"
	auth.target = in.target()
	call(in, 409)
	in.RunID = reply.RunID
	auth.target = in.target()
	stopped := call(in, 202)
	if got := call(in, 202); got != stopped {
		t.Fatal("retry lost the stop result")
	}
	auth.calls, auth.revoke = 0, true
	call(in, 403)
	auth.revoke = false
	changed = in
	changed.RunID = "other-run"
	auth.target = changed.target()
	call(changed, 409)
	auth.target = sent.target()
	if got := call(sent, 202); got != reply {
		t.Fatal("replay after stop lost the original reply")
	}
	in.Key = "different-stop"
	auth.target = in.target()
	call(in, 409)
}

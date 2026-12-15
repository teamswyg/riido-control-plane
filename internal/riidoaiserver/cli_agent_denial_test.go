package riidoaiserver

import "testing"

func TestCLIAgentDenialStage(t *testing.T) {
	f := newDirectCallFixture(t, "agent-assignments", false)
	in := cliAgentExecution{WorkspaceID: f.evidence.WorkspaceID, TeamID: f.evidence.Context.TeamID, TaskID: f.evidence.TaskID, AgentID: "agent-owned-codex", Action: "agent-start", Key: "private-key-label", Message: "Private fixture text"}
	auth := &cliAgentAuthority{target: in.target()}
	f.s.config.SessionWriteAuthorizer = auth
	var stages []string
	f.s.config.CLIAgentDenied = func(stage string) { stages = append(stages, stage) }
	call := cliAgentCaller(t, f)
	changed := in
	changed.Message += "!"
	call(changed, 403)
	auth.calls = 0
	auth.revoke = true
	call(in, 403)
	auth.revoke = false
	f.status = 403
	call(in, 403)
	f.status = 200
	if len(f.threads(t)) != 1 {
		t.Fatal("denied request was published")
	}
	call(in, 202)
	if len(stages) != 3 || stages[0] != "initial_authorization" || stages[1] != "reauthorization" || stages[2] != "task_evidence" {
		t.Fatalf("unexpected stages: %q", stages)
	}
}

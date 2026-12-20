package riidoaiserver

import (
	"encoding/json"
	"testing"
)

func TestCLIAgentExecutionReceiptCompatibility(t *testing.T) {
	f := newDirectCallFixture(t, "agent-assignments", false)
	start := cliAgentExecution{WorkspaceID: f.evidence.WorkspaceID, TeamID: f.evidence.Context.TeamID, TaskID: f.evidence.TaskID, AgentID: "agent-owned-codex", Action: "agent-start", Key: "initial", Message: "Read the logs"}
	auth := &cliAgentAuthority{target: start.target()}
	f.s.config.SessionWriteAuthorizer = auth
	call := cliAgentCaller(t, f)
	first := call(start, 202)
	reply := start
	reply.Action, reply.ThreadID, reply.AssignmentID, reply.RunID = "agent-send", first.ThreadID, first.AssignmentID, first.RunID
	reply.Key, reply.Message = "reply", "Inspect the request"
	auth.target = reply.target()
	second := call(reply, 202)

	// Old snapshots contain the action response directly. Round-trip both
	// formats through JSON to exercise a restart without changing the wire API.
	receipts := f.snapshots.snapshot.TaskRequestReceipts
	raw, err := json.Marshal(receipts)
	if err != nil {
		t.Fatal(err)
	}
	var old map[string]AIAgentTaskActionResponse
	if err = json.Unmarshal(raw, &old); err != nil {
		t.Fatal(err)
	}
	count := 0
	for key, receipt := range receipts {
		if receipt.CLIContentDigest != "" {
			count++
			if old[key].ThreadID == "" {
				t.Fatal("old snapshot reader lost the stored response")
			}
		}
	}
	if count != 2 {
		t.Fatalf("got %d CLI bindings, want two", count)
	}
	legacy, err := json.Marshal(old)
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{raw, legacy} {
		f.snapshots.snapshot.TaskRequestReceipts = nil
		if err = json.Unmarshal(data, &f.snapshots.snapshot.TaskRequestReceipts); err != nil {
			t.Fatal(err)
		}
		auth.target = start.target()
		if call(start, 202) != first {
			t.Fatal("original start was not recovered")
		}
		auth.target = reply.target()
		if call(reply, 202) != second {
			t.Fatal("original reply was not recovered")
		}
		// Another message in this exact run cannot validate the wrong key.
		changed := start
		changed.Message = reply.Message
		auth.target = changed.target()
		call(changed, 409)
		changed = reply
		changed.Message = start.Message
		auth.target = changed.target()
		call(changed, 409)
	}
}

package riidoaiserver

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type cliAgentAuthority struct {
	target SessionWriteTarget
	calls  int
	revoke bool
}

func (a *cliAgentAuthority) AuthorizeSessionWrite(_ context.Context, _ string, target SessionWriteTarget) (string, error) {
	a.calls++
	if target != a.target || (a.revoke && a.calls > 1) {
		return "", ErrAuthorizationForbidden
	}
	return "user-1", nil
}

func cliAgentCaller(t *testing.T, f *commentCallFixture) func(cliAgentExecution, int) cliAgentResult {
	t.Helper()
	return func(in cliAgentExecution, expected int) cliAgentResult {
		t.Helper()
		b, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, cliAgentExecutionPath, bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+externalSessionTicketPrefix+base64.RawURLEncoding.EncodeToString(make([]byte, 32)))
		w := httptest.NewRecorder()
		f.s.Handler().ServeHTTP(w, req)
		if w.Code != expected {
			t.Fatalf("%s want %d got %d %s", in.Action, expected, w.Code, w.Body.String())
		}
		var result cliAgentResult
		if expected == 202 && json.Unmarshal(w.Body.Bytes(), &result) != nil {
			t.Fatal("bad execution result")
		}
		return result
	}
}

func TestCLIAgentTargetOwnership(t *testing.T) {
	in := cliAgentExecution{TaskID: "t", AgentID: "a", ThreadID: "th", AssignmentID: "a1", RunID: "r", Action: "agent-send"}
	thread := AIAgentTaskThreadHistoryRecord{TaskID: "t", AgentID: "a", ThreadID: "th", AssignmentID: "a1", RunID: "r", RequestedBy: "owner", AssignmentState: AgentAssignmentStateRunning}
	history := AIAgentTaskThreadHistoryCollectionResponse{TaskID: "t", Threads: []AIAgentTaskThreadHistoryRecord{thread}}
	if in.checkThread("peer", history) == nil || in.checkThread("owner", history) != nil {
		t.Fatal("incorrect ownership check")
	}
	for _, state := range []AgentAssignmentState{AgentAssignmentStateStopped, AgentAssignmentStateCompleted, AgentAssignmentStateStopping, AgentAssignmentStateFailed, AgentAssignmentStateUnassigned} {
		history.Threads[0].AssignmentState = state
		if in.checkThread("owner", history) == nil {
			t.Fatalf("allowed state %s", state)
		}
	}
}

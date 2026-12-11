package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestDeveloperReadThreadsProjectVisibleMessagesOnly(t *testing.T) {
	s, v, store := developerReadFixture(t)
	public := AIAgentTaskThreadRecord{ThreadID: "public-thread", TaskID: "task-read", AgentID: "agent-public-openclaw", RunID: "run-public", RequestedBy: "private-owner-identity", Message: "Visible answer", WorkStatus: AgentWorkStatusIdle, AssignmentState: AgentAssignmentStateCompleted}
	for i := range 55 {
		public.Lines = append(public.Lines, AgentThreadProgressLine{Seq: i + 1, Message: fmt.Sprintf("Visible line %d", i), ObservedAt: time.Now().UTC()})
	}
	hidden := public
	hidden.ThreadID = "private-thread"
	hidden.AgentID = "agent-private-cursor"
	hidden.Message = "private-result"
	store.taskThreads["task-read"] = []AIAgentTaskThreadRecord{public, hidden}
	w := developerReadResponse(t, s, v, developerReadTestBase+"/threads", "user-3", false)
	if w.Code != 200 || strings.Contains(w.Body.String(), "private-thread") || strings.Contains(w.Body.String(), "Visible answer") {
		t.Fatal("thread list visibility/projection", w.Code, w.Body.String())
	}
	for _, suffix := range []string{"/public-thread", "/public-thread?cursor=1"} {
		w = developerReadResponse(t, s, v, developerReadTestBase+"/threads"+suffix, "user-3", false)
		var data struct {
			Messages []developerMessage `json:"messages"`
			Next     string             `json:"next_cursor"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || len(data.Messages) == 0 || len(data.Messages) > 50 {
			t.Fatal("message pagination", w.Code, w.Body.String())
		}
		for _, secret := range []string{"private-owner-identity", "execution_context", "agent_snapshot", "active_stream", "requested_by", "native_session"} {
			if strings.Contains(w.Body.String(), secret) {
				t.Fatal("internal field leaked", secret)
			}
		}
	}
	for _, id := range []string{"private-thread", "missing"} {
		if w := developerReadResponse(t, s, v, developerReadTestBase+"/threads/"+id, "user-3", false); w.Code != 404 {
			t.Fatal("hidden thread existence leaked", w.Code)
		}
	}
	if w := developerReadResponse(t, s, v, strings.Replace(developerReadTestBase, "task-read", "other-task", 1)+"/threads/public-thread", "user-3", true); w.Code != 404 {
		t.Fatal("thread crossed task scope", w.Code)
	}
}

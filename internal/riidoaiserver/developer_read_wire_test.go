package riidoaiserver

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

// Optional synthetic loopback fixture for the monolith's PostgreSQL/HTTP suite.
// The file contains only a local URL. No original user credential enters CP.
func TestDeveloperReadProxyWireFixture(t *testing.T) {
	file := os.Getenv("RIIDO_DEVELOPER_READ_FIXTURE_FILE")
	if file == "" {
		t.Skip("cross-repository loopback fixture is opt-in")
	}
	_, v, store := developerReadFixture(t)
	v.key = strings.Repeat("r", 32)
	for id, agent := range store.agents {
		agent.WorkspaceID = "oap-workspace"
		store.agents[id] = agent
	}
	store.taskThreads["oap-task"] = []AIAgentTaskThreadRecord{
		{ThreadID: "wire-thread", TaskID: "oap-task", AgentID: "agent-public-openclaw", RunID: "wire-run", Message: "Wire visible answer", AssignmentState: AgentAssignmentStateCompleted, WorkStatus: AgentWorkStatusIdle},
		{ThreadID: "wire-private-thread", TaskID: "oap-task", AgentID: "agent-private-cursor", RunID: "private-run", Message: "private-answer", AssignmentState: AgentAssignmentStateCompleted, WorkStatus: AgentWorkStatusIdle},
	}
	server := httptest.NewUnstartedServer(NewServer(ServerConfig{AIAgentClient: store, DeveloperReads: v}).Handler())
	v.resource = "http://" + server.Listener.Addr().String()
	server.Start()
	defer server.Close()
	handle, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = handle.WriteString(server.URL); err != nil {
		t.Fatal(err)
	}
	_ = handle.Close()
	defer os.Remove(file)
	timer := time.NewTimer(120 * time.Second)
	defer timer.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if _, err := os.Stat(file + ".stop"); err == nil {
				return
			}
		case <-timer.C:
			t.Fatal("loopback fixture timed out")
		case <-t.Context().Done():
			return
		}
	}
}

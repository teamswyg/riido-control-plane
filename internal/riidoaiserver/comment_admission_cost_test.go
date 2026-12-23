package riidoaiserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type singleDirectoryRead struct{ *assignableReadProbe }

func (s singleDirectoryRead) ListAIAgentTaskAssignableAgents(ctx context.Context, p AuthorizationResult, task string) (AgentClientListResponse, error) {
	if s.calls > 0 {
		s.calls++
		return AgentClientListResponse{}, context.DeadlineExceeded
	}
	return s.assignableReadProbe.ListAIAgentTaskAssignableAgents(ctx, p, task)
}

func TestCommentAdmissionOneDirectoryRead(t *testing.T) {
	key := strings.Repeat("k", 32)
	evidence := verifiedCommentDelivery{EventID: "event", CommentID: "comment", TaskID: "task", AgentID: "agent-public-openclaw", WorkspaceID: defaultAIAgentClientWorkspaceID, PrincipalID: "user-1", Body: "Review this task", Context: AIAgentTaskContext{Component: AIAgentTaskContextComponent{ID: "task", ComponentType: "task", Title: "Test task"}, Document: AIAgentTaskContextDocument{Content: "Test body"}}}
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_ = json.NewEncoder(w).Encode(evidence)
	}))
	defer origin.Close()
	store := NewDevelopmentAIAgentClientStore()
	probe := &singleDirectoryRead{&assignableReadProbe{DevelopmentAIAgentClientStore: store}}
	assignments := NewStoreWithConfig(StoreConfig{AgentRegistry: store})
	defer assignments.Close()
	h := NewServer(ServerConfig{AIAgentClient: probe, Assignment: assignments, CommentDelivery: CommentDeliveryConfig{EvidenceBaseURL: origin.URL, Key: key}}).Handler()
	for i := 0; i < 2; i++ {
		r := httptest.NewRequest(http.MethodPost, "/internal/agent-comment-deliveries", strings.NewReader(`{"event_id":"event"}`))
		r.Header.Set(CommentDeliveryKeyHeader, key)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusAccepted || probe.calls != 1 {
			t.Fatalf("delivery %d returned %d, directory reads=%d", i+1, w.Code, probe.calls)
		}
	}
	poll, err := assignments.PollAgent(t.Context(), evidence.AgentID, PollRequest{DaemonID: "daemon-shared-studio", DeviceID: "device-shared-studio", RuntimeID: "runtime-openclaw-shared"})
	if err != nil || poll.Action != PollStart || poll.Assignment == nil || !strings.Contains(poll.Assignment.Prompt, evidence.Body) || !strings.Contains(poll.Assignment.Prompt, "Decide who should do the work") {
		t.Fatalf("missing deliverable prompt, err=%v", err)
	}
}

func BenchmarkMentionDirectory(b *testing.B) {
	s := NewDevelopmentAIAgentClientStore()
	p := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	for i := range 100 {
		a := s.agents["agent-public-openclaw"]
		a.AgentID = fmt.Sprintf("agent-%d", i)
		s.agents[a.AgentID] = a
	}
	for i := range 5000 {
		id := fmt.Sprintf("task-%d", i)
		state := AgentAssignmentStateCompleted
		if i%37 == 0 {
			state = AgentAssignmentStateRunning
		}
		s.taskThreads[id] = []AIAgentTaskThreadRecord{{AgentID: fmt.Sprintf("agent-%d", i%100), ThreadID: id, AssignmentState: state}}
	}
	if len(s.visibleAgents(p)) < 100 {
		b.Fatal("fixture not visible")
	}
	for b.Loop() {
		_ = s.visibleAgents(p)
	}
}

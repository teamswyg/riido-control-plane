package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLargeHistoryFirstDelivery(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	client, assignments := newMembershipDynamoReplica(t, f)
	now := time.Now().UTC()
	for i := range 160 {
		id := fmt.Sprintf("unrelated-%05d", i)
		msg := strings.Repeat("검토한 변경 [details](https://example.org/code) 내용과 실행 결과를 확인했습니다. ", 8)
		th := AIAgentTaskThreadRecord{ThreadID: id, ConversationID: "comment:" + id, TaskID: id, AgentID: "agent-public-openclaw", AssignmentID: id, AssignmentState: AgentAssignmentStateCompleted, StartedAt: now, CompletedAt: now, Message: msg, ResultMessage: msg}
		for j := range 35 {
			th.Lines = append(th.Lines, AgentThreadProgressLine{Seq: j + 1, Message: fmt.Sprintf("Review %s - %d - [source](https://example.org/%x) ", id, j, (int64(i)*3571+int64(j))*2194768), ObservedAt: now})
		}
		client.taskThreads[id] = []AIAgentTaskThreadRecord{th}
	}
	if err := client.saveSnapshot(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := client.forceReloadMembershipSnapshot(t.Context()); err != nil {
		t.Fatal(err)
	}
	const id = "unrelated-00000"
	client.taskThreads[id][0].Lines[0].Message = "mutated"
	if err := client.forceReloadMembershipSnapshot(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(client.taskThreads[id][0].Lines[0].Message, "Review ") {
		t.Fatal("writer mutated verified history")
	}
	const key = "comment-publication-fixture-key-32"
	evidence := verifiedCommentDelivery{EventID: "event", CommentID: "comment", RootCommentID: "root", TaskID: "task", AgentID: "agent-public-openclaw", WorkspaceID: defaultAIAgentClientWorkspaceID, PrincipalID: "user-1", Body: "Compare plans A and B and produce a cost table for ten people.", Context: AIAgentTaskContext{Component: AIAgentTaskContextComponent{ID: "task", ComponentType: "task", Title: "Compare plans"}}}
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_ = json.NewEncoder(w).Encode(evidence)
	}))
	t.Cleanup(endpoint.Close)
	server := func(client AIAgentClientStore, store *Store) Server {
		s := NewServer(ServerConfig{AIAgentClient: client, Assignment: store, CommentDelivery: CommentDeliveryConfig{EvidenceBaseURL: endpoint.URL, Key: key}})
		s.commentReactions = nil
		return s
	}
	submit := func(s Server) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/internal/agent-comment-deliveries", strings.NewReader(`{"event_id":"event"}`))
		r.Header.Set(CommentDeliveryKeyHeader, key)
		w := httptest.NewRecorder()
		s.handleCommentDelivery(w, r)
		return w
	}

	start := time.Now()
	w := submit(server(client, assignments))
	t.Logf("POST %d took %s", w.Code, time.Since(start))
	if w.Code != 202 {
		t.Fatal(w.Body.String())
	}
	var got AIAgentTaskActionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.AssignmentID == "" {
		t.Fatal("missing assignment")
	}
	second, _ := newMembershipDynamoReplica(t, f)
	if threads := second.taskThreads[evidence.TaskID]; len(threads) != 1 || threads[0].ConversationID != "comment:root" || threads[0].AssignmentID != got.AssignmentID {
		t.Fatal("missing comment link after reopen")
	}
}

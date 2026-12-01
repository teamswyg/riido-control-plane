package riidoaiserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestHistoryResponsePreservesReactionDelivery(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	action, err := store.CreateAIAgentTaskAgentAssignment(t.Context(), principal, "reaction-history", AssignAIAgentTaskRequest{
		AgentID: "agent-owned-codex", AssignmentID: "run", Instruction: "fixture",
		SourceCommentID: "comment", commentInvocation: &CommentInvocation{EvidenceEventID: "event"},
	})
	if err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	store.taskThreads[action.TaskID][0].WorkStatus = AgentWorkStatusRunning
	store.taskThreads[action.TaskID][0].AssignmentState = AgentAssignmentStateRunning
	store.taskThreads[action.TaskID][0].CommentKind = ""
	store.mu.Unlock()
	release := make(chan struct{})
	delivered := make(chan string, 1)
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Emoji string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || r.Method != http.MethodPut ||
			r.URL.Path != "/internal/agent-comment-deliveries/event/reaction" || r.Header.Get(CommentDeliveryKeyHeader) != "key" {
			t.Error("unexpected reaction request")
		}
		<-release
		w.WriteHeader(http.StatusNoContent)
		delivered <- body.Emoji
	}))
	defer endpoint.Close()
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	defer unblock()
	auth, err := NewStaticTokenAuthorizer([]StaticTokenCredential{{PrincipalID: "user-1", Token: "owner-token", Scopes: []string{"ai-agent:*"}}})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewServer(ServerConfig{AIAgentClient: store, Authorizer: auth, CommentDelivery: CommentDeliveryConfig{
		EvidenceBaseURL: endpoint.URL, Key: "key", HTTPClient: endpoint.Client(),
	}}).Handler()
	req := httptest.NewRequest(http.MethodGet, "/v3/client/workspaces/"+principal.WorkspaceID+"/ai-agent/tasks/"+action.TaskID+"/threads", nil)
	req.Header.Set(aiAgentTokenHeader, "owner-token")
	resp := httptest.NewRecorder()
	done := make(chan struct{})
	go func() { handler.ServeHTTP(resp, req); close(done) }()
	select {
	case <-done:
		if resp.Code != http.StatusOK {
			t.Fatalf("status=%d", resp.Code)
		}
	case <-time.After(time.Second):
		t.Fatal("HTTP response waited for reaction delivery")
	}
	unblock()
	select {
	case emoji := <-delivered:
		if emoji != "1f440" {
			t.Fatalf("unexpected reaction %q", emoji)
		}
	case <-time.After(time.Second):
		t.Fatal("reaction did not finish after the response")
	}
}

package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type conflictingLinkRegistry struct{ *PersistentAIAgentClientStore }

func (conflictingLinkRegistry) RegisterCommentThreadLink(context.Context, string, string, AssignAIAgentTaskRequest) (string, bool, error) {
	return "", false, errTaskAgentSnapshotChanged
}

// The link is only an optimization: when its save keeps conflicting, the
// comment request still starts and its publication places the reply.
func TestCommentThreadLinkRegisterFailureStillStartsExecution(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	client, assignments := newMembershipDynamoReplica(t, f)
	const key = "comment-publication-fixture-key-32"
	evidence := verifiedCommentDelivery{EventID: "event", CommentID: "comment", RootCommentID: "root", TaskID: "task", AgentID: "agent-public-openclaw", WorkspaceID: defaultAIAgentClientWorkspaceID, PrincipalID: "user-1", Body: "Compare plans A and B.", Context: AIAgentTaskContext{Component: AIAgentTaskContextComponent{ID: "task", ComponentType: "task", Title: "Compare plans"}}}
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_ = json.NewEncoder(w).Encode(evidence)
	}))
	t.Cleanup(endpoint.Close)
	s := NewServer(ServerConfig{AIAgentClient: conflictingLinkRegistry{client}, Assignment: assignments, CommentDelivery: CommentDeliveryConfig{EvidenceBaseURL: endpoint.URL, Key: key}, CommentThreadEarlyLink: true})
	s.commentReactions = nil
	r := httptest.NewRequest(http.MethodPost, "/internal/agent-comment-deliveries", strings.NewReader(`{"event_id":"event"}`))
	r.Header.Set(CommentDeliveryKeyHeader, key)
	w := httptest.NewRecorder()
	s.handleCommentDelivery(w, r)
	var response AIAgentTaskActionResponse
	if w.Code != http.StatusAccepted || json.Unmarshal(w.Body.Bytes(), &response) != nil {
		t.Fatalf("a failed link registration blocked the request: %d %s", w.Code, w.Body.String())
	}
	client.mu.Lock()
	defer client.mu.Unlock()
	thread, ok := client.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, response.AssignmentID)
	if !ok || thread.ConversationID != "comment:root" {
		t.Fatalf("unlinked request was not placed in its comment: %+v", thread)
	}
}

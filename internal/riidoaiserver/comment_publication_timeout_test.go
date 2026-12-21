package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type timeoutCommentPublisher struct {
	*PersistentAIAgentClientStore
	assignmentID string
}

func (s *timeoutCommentPublisher) CreateAIAgentTaskAgentAssignment(_ context.Context, _ AuthorizationResult, _ string, req AssignAIAgentTaskRequest) (AIAgentTaskActionResponse, error) {
	s.assignmentID = req.AssignmentID
	return AIAgentTaskActionResponse{}, context.DeadlineExceeded
}

// Use the production Dynamo adapters: the in-memory store has no publication
// rollback and therefore cannot reproduce cancellation followed by a stale fence.
func TestCommentPublicationTimeoutRetriesSameDurableExecutionAfterRestart(t *testing.T) {
	for _, state := range []string{"queued", "running", "completed", "cancelled"} {
		t.Run(state, func(t *testing.T) { checkCommentPublicationTimeoutRetry(t, state, false, true) })
	}
}

func checkCommentPublicationTimeoutRetry(t *testing.T, state string, projectRuntimeEvent, earlyLink bool) {
	t.Helper()
	f := newMembershipSharedDynamoFixture(t)
	client, assignments := newMembershipDynamoReplica(t, f)
	publisher := &timeoutCommentPublisher{PersistentAIAgentClientStore: client}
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
		s := NewServer(ServerConfig{AIAgentClient: client, Assignment: store, CommentDelivery: CommentDeliveryConfig{EvidenceBaseURL: endpoint.URL, Key: key}, CommentThreadEarlyLink: earlyLink})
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
	if w := submit(server(publisher, assignments)); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("timeout must remain retryable: %d %s", w.Code, w.Body.String())
	}
	projection, found, err := assignments.operationStore.(AssignmentProjectionReader).LoadAssignmentProjection(t.Context(), publisher.assignmentID)
	if err != nil || !found || projection.Assignment.State != AssignmentQueued {
		t.Fatalf("timeout cancelled durable request: found=%v state=%s err=%v", found, projection.Assignment.State, err)
	}
	if state == "cancelled" {
		_, err := assignments.CancelAssignment(t.Context(), evidence.TaskID, CancelAssignmentRequest{AgentID: evidence.AgentID, AssignmentID: publisher.assignmentID, Reason: "explicit user stop"})
		if err != nil {
			t.Fatal(err)
		}
	} else if state != "queued" {
		advanceFailedPublicationExecution(t, assignments, projection.Assignment, state)
	}
	var runtimeThread AIAgentTaskThreadRecord
	if projectRuntimeEvent {
		runtimeThread = projectCommentPublicationRuntimeEvent(t, client, evidence, publisher.assignmentID, state, earlyLink)
	}
	want := AIAgentTaskActionResponse{}
	applyAssignmentStateActionResponse(&want, AssignmentState(state))
	// A fresh process must reuse the request and generation, not merely a cache.
	restartedClient, restartedAssignments := newMembershipDynamoReplica(t, f)
	restarted := server(restartedClient, restartedAssignments)
	for attempt := 0; attempt < 2; attempt++ {
		w := submit(restarted)
		if w.Code != http.StatusAccepted {
			t.Fatalf("retry %d: %d %s", attempt, w.Code, w.Body.String())
		}
		var response AIAgentTaskActionResponse
		if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.AssignmentID != publisher.assignmentID || response.AssignmentState != want.AssignmentState {
			t.Fatalf("retry changed execution: %+v %v", response, err)
		}
	}
	assertCommentPublicationRetryThreads(t, restartedClient, evidence, projectRuntimeEvent, runtimeThread)
}

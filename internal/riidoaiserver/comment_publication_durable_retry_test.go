package riidoaiserver

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type commentHistoryUnavailableClient struct {
	*PersistentAIAgentClientStore
}

func (s *commentHistoryUnavailableClient) ListAIAgentTaskThreadHistory(context.Context, AuthorizationResult, string) (AIAgentTaskThreadHistoryCollectionResponse, error) {
	return AIAgentTaskThreadHistoryCollectionResponse{}, context.DeadlineExceeded
}

// A runtime event can be published after assignment creation timed out. Retrying
// that request must restore the source comment without preparing a second run.
func TestCommentPublicationDurableRetryDoesNotRecomposeConversation(t *testing.T) {
	checkMissingCommentPublication(t, false, "running")
}

func checkMissingCommentPublication(t *testing.T, early bool, state string) {
	t.Helper()
	f := newMembershipSharedDynamoFixture(t)
	client, assignments := newMembershipDynamoReplica(t, f)
	publisher := &timeoutCommentPublisher{PersistentAIAgentClientStore: client}
	const key = "comment-publication-fixture-key-32"
	evidence := verifiedCommentDelivery{
		EventID: "event", CommentID: "comment", RootCommentID: "root",
		TaskID: "task", AgentID: "agent-public-openclaw",
		WorkspaceID: defaultAIAgentClientWorkspaceID, PrincipalID: "user-1",
		Body: "Compare plans A and B and produce a cost table for ten people.",
		Context: AIAgentTaskContext{Component: AIAgentTaskContextComponent{
			ID: "task", ComponentType: "task", Title: "Compare plans",
		}},
	}
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		_ = json.NewEncoder(w).Encode(evidence)
	}))
	t.Cleanup(endpoint.Close)
	server := func(client AIAgentClientStore, store *Store) Server {
		s := NewServer(ServerConfig{
			AIAgentClient: client, Assignment: store,
			CommentDelivery: CommentDeliveryConfig{EvidenceBaseURL: endpoint.URL, Key: key},
		})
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
		t.Fatalf("first publication must time out: %d", w.Code)
	}
	projection, found, err := assignments.operationStore.(AssignmentProjectionReader).LoadAssignmentProjection(t.Context(), publisher.assignmentID)
	if err != nil || !found {
		t.Fatalf("durable assignment missing: found=%v err=%v", found, err)
	}
	advanceFailedPublicationExecution(t, assignments, projection.Assignment, state)
	if early {
		other, journal := newMembershipDynamoReplica(t, f)
		eventServer := server(other, journal)
		event := TaskEvent{TaskID: evidence.TaskID, AgentID: evidence.AgentID, AssignmentID: publisher.assignmentID}
		if err := eventServer.ensureEventCommentPublication(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		if err := eventServer.ensureEventCommentPublication(t.Context(), event); err != nil {
			t.Fatal(err)
		}
		client = other
	}
	runtimeThread := projectCommentPublicationRuntimeEvent(t, client, evidence, publisher.assignmentID, state, early)
	if early && state == "completed" && runtimeThread.ResultMessage != "runtime result before publication retry" {
		t.Fatalf("lost terminal reply: %q", runtimeThread.ResultMessage)
	}
	restartedClient, restartedAssignments := newMembershipDynamoReplica(t, f)
	if early {
		assertCommentPublicationRetryThreads(t, restartedClient, evidence, true, runtimeThread)
	}
	restarted := server(&commentHistoryUnavailableClient{restartedClient}, restartedAssignments)
	for range 2 {
		if w := submit(restarted); w.Code != http.StatusAccepted {
			t.Fatalf("durable retry must restore the original comment without a history read: %d %s", w.Code, w.Body.String())
		}
	}
	assertCommentPublicationRetryThreads(t, restartedClient, evidence, true, runtimeThread)
}

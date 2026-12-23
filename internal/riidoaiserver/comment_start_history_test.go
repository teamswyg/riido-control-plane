package riidoaiserver

import (
	"sync/atomic"
	"testing"
)

func TestCommentStartUsesOneAuthorizedHistoryRead(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	client, _ := newMembershipDynamoReplica(t, f)
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	if _, err := client.AssignAIAgentTask(t.Context(), principal, "task", AssignAIAgentTaskRequest{AgentID: "agent-public-openclaw"}); err != nil {
		t.Fatal(err)
	}
	var reads atomic.Int32
	f.mu.Lock()
	f.beforeSnapshotRead = func() { reads.Add(1) }
	f.mu.Unlock()
	s := Server{aiAgent: client}
	h, err := s.commentConversationHistory(t.Context(), principal, verifiedCommentDelivery{TaskID: "task", RootCommentID: "root"}, &AssignAIAgentTaskRequest{})
	if err != nil || len(h.Threads) != 1 || reads.Load() != 1 {
		t.Fatalf("history rows=%d reads=%d err=%v", len(h.Threads), reads.Load(), err)
	}
}

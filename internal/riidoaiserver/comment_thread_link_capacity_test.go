package riidoaiserver

import (
	"fmt"
	"testing"
	"time"
)

// The links share one DynamoDB item. Past the cap a request runs unlinked and
// the existing publication retry repairs it, instead of failing every save.
func TestCommentThreadLinkCapacityFallsBackToUnlinked(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	store.mu.Lock()
	store.pendingCommentThreadLinks = map[string]pendingCommentThreadLink{}
	for i := range maxPendingCommentThreadLinks {
		store.pendingCommentThreadLinks[fmt.Sprintf("asn-full-%d", i)] = pendingCommentThreadLink{TaskID: evidence.TaskID, AgentID: evidence.AgentID, RegisteredAt: time.Now()}
	}
	store.mu.Unlock()
	if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-over-cap", request); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.pendingCommentThreadLinks["asn-over-cap"]; ok || len(store.pendingCommentThreadLinks) != maxPendingCommentThreadLinks {
		t.Fatalf("links grew past the cap: %d", len(store.pendingCommentThreadLinks))
	}
}

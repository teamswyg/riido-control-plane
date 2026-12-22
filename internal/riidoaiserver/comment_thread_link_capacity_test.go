package riidoaiserver

import (
	"crypto/sha256"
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

// A link whose legacy conversation list would overflow the links item is not
// registered, so the request runs unlinked instead of failing its save.
func TestCommentThreadLinkOverItemBudgetRunsUnlinked(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	for i := 0; i < 40000; i++ {
		request.legacyCommentConversations = append(request.legacyCommentConversations, fmt.Sprintf("%032x", sha256.Sum256([]byte(fmt.Sprint(i)))))
	}
	_, registered, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-oversized", request)
	if err != nil || registered {
		t.Fatalf("oversized link registered=%v err=%v", registered, err)
	}
	if _, kept := store.pendingCommentThreadLinks["asn-oversized"]; kept {
		t.Fatal("oversized link was stored")
	}
}

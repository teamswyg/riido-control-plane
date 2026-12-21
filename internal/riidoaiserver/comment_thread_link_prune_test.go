package riidoaiserver

import (
	"testing"
	"time"
)

func TestCommentThreadLinkSkipsUnlinkableRequestsAndPrunesStaleLinks(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	unlinkable := request
	unlinkable.commentInvocation = nil
	if err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-plain", unlinkable); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	store.pendingCommentThreadLinks = map[string]pendingCommentThreadLink{"asn-stale": {TaskID: evidence.TaskID, AgentID: evidence.AgentID, RegisteredAt: time.Now().Add(-pendingCommentThreadLinkTTL - time.Minute)}}
	store.mu.Unlock()
	if err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-fresh", request); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.pendingCommentThreadLinks["asn-fresh"]; !ok || len(store.pendingCommentThreadLinks) != 1 {
		t.Fatalf("links after register: %+v", store.pendingCommentThreadLinks)
	}
}

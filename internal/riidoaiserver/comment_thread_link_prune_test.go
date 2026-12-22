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
	if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-plain", unlinkable); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	store.pendingCommentThreadLinks = map[string]pendingCommentThreadLink{"asn-stale": {TaskID: evidence.TaskID, AgentID: evidence.AgentID, RegisteredAt: time.Now().Add(-pendingCommentThreadLinkTTL - time.Minute)}}
	store.mu.Unlock()
	if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-fresh", request); err != nil {
		t.Fatal(err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.pendingCommentThreadLinks["asn-fresh"]; !ok || len(store.pendingCommentThreadLinks) != 1 {
		t.Fatalf("links after register: %+v", store.pendingCommentThreadLinks)
	}
}

// A link an early event consumed marks a publication still owed; pruning it
// would make the retry treat the linked thread as already published.
func TestCommentThreadLinkPruneKeepsConsumedLinks(t *testing.T) {
	store := NewDevelopmentAIAgentClientStore()
	evidence, request := commentThreadLinkFixture()
	if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-consumed", request); err != nil {
		t.Fatal(err)
	}
	recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, "asn-consumed")
	store.mu.Lock()
	defer store.mu.Unlock()
	store.prunePendingCommentThreadLinksLocked(time.Now().Add(pendingCommentThreadLinkTTL + time.Hour))
	if _, kept := store.pendingCommentThreadLinks["asn-consumed"]; !kept {
		t.Fatal("prune dropped a link whose publication is still owed")
	}
	store.prunePendingCommentThreadLinksLocked(time.Now().Add(pendingCommentThreadLinkConsumedTTL + time.Hour))
	if _, kept := store.pendingCommentThreadLinks["asn-consumed"]; kept {
		t.Fatal("a publication that never finishes kept its link forever")
	}
}

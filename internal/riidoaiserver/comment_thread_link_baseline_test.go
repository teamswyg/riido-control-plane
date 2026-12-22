package riidoaiserver

import (
	"testing"
	"time"
)

// A link write saves the whole cached snapshot. It must not restore another
// replica's unrelated change that landed after this replica's last load.
func TestCommentThreadLinkWriteKeepsOtherReplicaChanges(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	linker, _ := newMembershipDynamoReplica(t, f)
	if err := linker.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	other, _ := newMembershipDynamoReplica(t, f)
	p := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	if _, err := other.UpdateAIAgentConfiguration(t.Context(), p, "agent-owned-claude", UpdateAgentConfigurationRequest{Name: "Renamed elsewhere"}); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	if _, _, err := linker.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-baseline", request); err != nil {
		t.Fatal(err)
	}
	fresh, _ := newMembershipDynamoReplica(t, f)
	fresh.mu.Lock()
	defer fresh.mu.Unlock()
	if name := fresh.agents["agent-owned-claude"].Name; name != "Renamed elsewhere" {
		t.Fatalf("link write restored a stale agent profile: %q", name)
	}
	if _, ok := fresh.pendingCommentThreadLinks["asn-baseline"]; !ok {
		t.Fatal("link write was lost")
	}
}

// Once the link expired, the linked thread itself still shows that its
// publication is owed, so a late retry completes it instead of skipping it.
// With early linking off, a thread without a link is never treated as owed.
func TestCommentThreadLinkExpiredLinkStillCompletesPublication(t *testing.T) {
	for _, earlyLink := range []bool{true, false} {
		store := NewDevelopmentAIAgentClientStore()
		evidence, request := commentThreadLinkFixture()
		request.AssignmentID = "asn-expired"
		request.commentThreadEarlyLink = earlyLink
		if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, request.AssignmentID, request); err != nil {
			t.Fatal(err)
		}
		recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, request.AssignmentID)
		store.mu.Lock()
		delete(store.pendingCommentThreadLinks, request.AssignmentID)
		store.mu.Unlock()
		principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: evidence.WorkspaceID}
		if _, err := store.CreateAIAgentTaskAgentAssignment(t.Context(), principal, evidence.TaskID, request); err != nil {
			t.Fatal(err)
		}
		store.mu.Lock()
		thread, _ := store.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, request.AssignmentID)
		store.mu.Unlock()
		if published := thread.RequestedBy == "user-1"; published != earlyLink {
			t.Fatalf("early link %v: owed publication completed=%v: %+v", earlyLink, published, thread)
		}
	}
}

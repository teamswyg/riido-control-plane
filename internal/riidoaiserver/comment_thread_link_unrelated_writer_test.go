package riidoaiserver

import (
	"testing"
	"time"
)

// A link change on one replica must not reject an unrelated save on another
// replica whose cache predates it, nor let that save drop the link.
func TestCommentThreadLinkChangeKeepsUnrelatedWritesWorking(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	linker, _ := newMembershipDynamoReplica(t, f)
	other, _ := newMembershipDynamoReplica(t, f)
	if err := other.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	if _, _, err := linker.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-unrelated", request); err != nil {
		t.Fatal(err)
	}
	p := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	if _, err := other.UpdateAIAgentConfiguration(t.Context(), p, "agent-owned-claude", UpdateAgentConfigurationRequest{Name: "Renamed with stale links"}); err != nil {
		t.Fatalf("unrelated save failed after a link change elsewhere: %v", err)
	}
	fresh, _ := newMembershipDynamoReplica(t, f)
	fresh.mu.Lock()
	defer fresh.mu.Unlock()
	if _, ok := fresh.pendingCommentThreadLinks["asn-unrelated"]; !ok || fresh.agents["agent-owned-claude"].Name != "Renamed with stale links" {
		t.Fatalf("unrelated save lost the link or its own change: links=%+v", fresh.pendingCommentThreadLinks)
	}
}

// A read made only to check other state (CLI transfer coverage) must not move
// the links baseline of a cache it did not restore, or the next save from that
// stale cache would erase another replica's link.
func TestCommentThreadLinkCheckOnlyReadKeepsLinkBaseline(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	linker, _ := newMembershipDynamoReplica(t, f)
	other, _ := newMembershipDynamoReplica(t, f)
	if err := other.ConfigureSnapshotCadence(time.Hour, time.Hour); err != nil {
		t.Fatal(err)
	}
	evidence, request := commentThreadLinkFixture()
	if _, _, err := linker.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-check-read", request); err != nil {
		t.Fatal(err)
	}
	if _, _, err := other.snapshotStore.LoadAIAgentClientSnapshot(t.Context()); err != nil {
		t.Fatal(err)
	}
	p := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	if _, err := other.UpdateAIAgentConfiguration(t.Context(), p, "agent-owned-claude", UpdateAgentConfigurationRequest{Name: "Renamed after a check read"}); err != nil {
		t.Fatal(err)
	}
	fresh, _ := newMembershipDynamoReplica(t, f)
	fresh.mu.Lock()
	defer fresh.mu.Unlock()
	if _, ok := fresh.pendingCommentThreadLinks["asn-check-read"]; !ok {
		t.Fatalf("a save after a check-only read erased another replica's link: %+v", fresh.pendingCommentThreadLinks)
	}
}

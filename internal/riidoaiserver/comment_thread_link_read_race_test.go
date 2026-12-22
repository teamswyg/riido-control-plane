package riidoaiserver

import (
	"sync/atomic"
	"testing"
)

// A link registered between a load's item query and its committed read must
// arrive in the same read as the manifest that lists it, or the load cannot
// decode and even unrelated work fails before its save.
func TestCommentThreadLinkWriteDuringLoadKeepsSnapshotReadable(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	linker, _ := newMembershipDynamoReplica(t, f)
	reader, _ := newMembershipDynamoReplica(t, f)
	evidence, request := commentThreadLinkFixture()
	var fired atomic.Bool
	f.mu.Lock()
	f.beforeOwnedSnapshotRead = func() {
		if fired.CompareAndSwap(false, true) {
			if _, _, err := linker.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-read-race", request); err != nil {
				t.Error(err)
			}
		}
	}
	f.mu.Unlock()
	snapshot, found, err := reader.snapshotStore.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !found {
		t.Fatalf("load racing a link write failed: found=%v err=%v", found, err)
	}
	if !fired.Load() {
		t.Fatal("the link write never raced the load")
	}
	if _, ok := snapshot.PendingCommentThreadLinks["asn-read-race"]; !ok {
		t.Fatalf("load paired the new manifest with stale links: %+v", snapshot.PendingCommentThreadLinks)
	}
}

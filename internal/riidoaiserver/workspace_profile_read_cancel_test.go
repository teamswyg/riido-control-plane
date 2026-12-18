package riidoaiserver

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestWorkspaceProfileReadGroupSurvivesLeaderCancellation(t *testing.T) {
	now := fixedSnapshotTestNow()
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshotTestRecord(now)); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: fixture.store}
	store.workspaceProfileReads.loadMu.Lock()
	locked := true
	defer func() {
		if locked {
			store.workspaceProfileReads.loadMu.Unlock()
		}
	}()
	leader, cancel := context.WithCancel(t.Context())
	defer cancel()
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	first, second := make(chan error, 1), make(chan error, 1)
	go func() {
		_, err := store.ListWorkspaceAssignedAgentProfiles(leader, principal)
		first <- err
	}()
	waitForWorkspaceProfileReaders(t, &store.workspaceProfileReads, 1)
	go func() {
		out, err := store.ListWorkspaceAssignedAgentProfiles(t.Context(), principal)
		if err == nil && out.SchemaVersion != SchemaVersion {
			err = errors.New("missing profile schema version")
		}
		second <- err
	}()
	waitForWorkspaceProfileReaders(t, &store.workspaceProfileReads, 2)
	cancel()
	if err := <-first; !errors.Is(err, context.Canceled) {
		t.Fatalf("leader error = %v", err)
	}
	store.workspaceProfileReads.loadMu.Unlock()
	locked = false
	if err := <-second; err != nil {
		t.Fatalf("follower failed after leader cancellation: %v", err)
	}
}

func waitForWorkspaceProfileReaders(t *testing.T, queue *workspaceProfileReadQueue, count int) {
	t.Helper()
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
		queue.mu.Lock()
		ready := queue.open != nil && len(queue.open.readers) == count
		queue.mu.Unlock()
		if ready {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("profile queue did not reach %d readers", count)
}

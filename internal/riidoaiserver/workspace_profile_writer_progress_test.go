package riidoaiserver

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkspaceProfileSlowReadDoesNotBlockWriter(t *testing.T) {
	fixture := newMembershipNativeScenario(t, "profile-writer-progress")
	entered, release := make(chan struct{}), make(chan struct{})
	var unblock sync.Once
	t.Cleanup(func() { unblock.Do(func() { close(release) }) })
	var first atomic.Bool
	fixture.f.mu.Lock()
	fixture.f.beforeSnapshotRead = func() {
		if first.CompareAndSwap(false, true) {
			close(entered)
			<-release
		}
	}
	fixture.f.mu.Unlock()
	principal := AuthorizationResult{PrincipalID: fixture.client.agents[fixture.agentID].OwnerPrincipalID, WorkspaceID: defaultAIAgentClientWorkspaceID}
	read := make(chan error, 1)
	go func() {
		_, err := fixture.client.ListWorkspaceAssignedAgentProfiles(t.Context(), principal)
		read <- err
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("profile read did not reach storage")
	}
	written := make(chan error, 1)
	go func() {
		_, err := fixture.client.UpdateAIAgentConfiguration(t.Context(), principal, fixture.agentID, UpdateAgentConfigurationRequest{Name: "committed while reading"})
		written <- err
	}()
	select {
	case err := <-written:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("slow profile I/O blocked writer")
	}
	unblock.Do(func() { close(release) })
	if err := <-read; err != nil {
		t.Fatal(err)
	}
	current, ok, err := fixture.client.snapshotStore.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !ok {
		t.Fatalf("committed snapshot: %t %v", ok, err)
	}
	for _, agent := range current.Agents {
		if agent.AgentID == fixture.agentID {
			if agent.Name != "committed while reading" {
				t.Fatal("profile read overwrote writer commit")
			}
			return
		}
	}
	t.Fatal("committed agent missing")
}

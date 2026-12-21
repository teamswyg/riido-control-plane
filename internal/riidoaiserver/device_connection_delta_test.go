package riidoaiserver

import (
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestDeviceConnectWritesOnlyChangedParts(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	a, _ := newMembershipDynamoReplica(t, f)
	owner := AuthorizationResult{PrincipalID: "owner", WorkspaceID: "one"}
	device, err := a.EnrollDeviceCredential(t.Context(), owner, "one", EnrollDeviceRequest{MachineID: "machine"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := newMembershipDynamoReplica(t, f)
	var broad atomic.Int32
	f.mu.Lock()
	f.beforeOwnedSnapshotRead = func() { broad.Add(1) }
	f.mu.Unlock()
	other := AuthorizationResult{PrincipalID: "reader", WorkspaceID: "two"}
	if _, err = b.ConnectAIAgentDeviceWithCredential(t.Context(), other, device.DeviceID, "invalid"); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatalf("invalid credential accepted: %v", err)
	}
	for i := range 2 {
		got, err := b.ConnectAIAgentDeviceWithCredential(t.Context(), other, device.DeviceID, device.DeviceSecret)
		if err != nil || !containsString(got.ConnectedWorkspaceIDs, "two") {
			t.Fatalf("connect %d: %v", i, err)
		}
	}
	if _, err = a.ConnectAIAgentDevice(t.Context(), owner, "another-machine"); err != nil {
		t.Fatal(err)
	}
	if broad.Load() != 0 {
		t.Errorf("connection dispatched %d whole snapshot saves", broad.Load())
	}
	at, err := a.DesktopPresenceLastSeenAt(t.Context(), other)
	if err != nil || at.IsZero() {
		t.Fatalf("missing grant on replica: %v", err)
	}
	restarted, _ := newMembershipDynamoReplica(t, f)
	if grant, err := restarted.DesktopPresenceLastSeenAt(t.Context(), other); err != nil || !grant.Equal(at) {
		t.Fatalf("grant lost after restart: %v", err)
	}
	if time.Since(at) > time.Minute {
		t.Fatal("old grant timestamp")
	}
}

func TestDeviceConnectConflictReauthorizesAndPreservesBothGrants(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	a, _ := newMembershipDynamoReplica(t, f)
	owner := AuthorizationResult{PrincipalID: "owner", WorkspaceID: "one"}
	d, err := a.EnrollDeviceCredential(t.Context(), owner, "one", EnrollDeviceRequest{MachineID: "machine"})
	if err != nil {
		t.Fatal(err)
	}
	b, _ := newMembershipDynamoReplica(t, f)
	first := AuthorizationResult{PrincipalID: "first", WorkspaceID: "two"}
	other := AuthorizationResult{PrincipalID: "other", WorkspaceID: "three"}
	var attempts atomic.Int32
	f.mu.Lock()
	f.beforeConnectionCommit = func() {
		if attempts.Add(1) == 1 {
			if _, err := b.ConnectAIAgentDeviceWithCredential(t.Context(), other, d.DeviceID, d.DeviceSecret); err != nil {
				t.Errorf("second connect: %v", err)
			}
		}
	}
	f.mu.Unlock()
	got, err := a.ConnectAIAgentDeviceWithCredential(t.Context(), first, d.DeviceID, d.DeviceSecret)
	if err != nil || attempts.Load() != 3 || !containsString(got.ConnectedWorkspaceIDs, "three") {
		t.Fatalf("retry lost workspace: attempts=%d err=%v", attempts.Load(), err)
	}
	restarted, _ := newMembershipDynamoReplica(t, f)
	for _, p := range []AuthorizationResult{other, first} {
		if at, err := restarted.DesktopPresenceLastSeenAt(t.Context(), p); err != nil || at.IsZero() {
			t.Fatalf("grant lost: %v", err)
		}
	}
}

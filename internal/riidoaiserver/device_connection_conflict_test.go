package riidoaiserver

import (
	"errors"
	"sync/atomic"
	"testing"
)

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

func TestDeviceConnectConflictRejectsRotatedCredential(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	a, _ := newMembershipDynamoReplica(t, f)
	owner := AuthorizationResult{PrincipalID: "owner", WorkspaceID: "one"}
	req := EnrollDeviceRequest{MachineID: "machine"}
	old, err := a.EnrollDeviceCredential(t.Context(), owner, "one", req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := newMembershipDynamoReplica(t, f)
	var attempts atomic.Int32
	f.mu.Lock()
	f.beforeConnectionCommit = func() {
		if attempts.Add(1) == 1 {
			if _, err := b.EnrollDeviceCredential(t.Context(), owner, "one", req); err != nil {
				t.Errorf("rotation: %v", err)
			}
		}
	}
	f.mu.Unlock()
	other := AuthorizationResult{PrincipalID: "other", WorkspaceID: "two"}
	_, err = a.ConnectAIAgentDeviceWithCredential(t.Context(), other, old.DeviceID, old.DeviceSecret)
	if !errors.Is(err, ErrAuthorizationUnauthenticated) || attempts.Load() != 1 {
		t.Fatalf("stale credential reused: %v", err)
	}
	if at, err := a.DesktopPresenceLastSeenAt(t.Context(), other); err != nil || !at.IsZero() {
		t.Fatalf("unauthorized grant published: %v", err)
	}
}

package riidoaiserver

import (
	"errors"
	"testing"
)

func TestDaemonPollChangedBindingUsesRecoveryAndRevocationWins(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	snapshot, d, agent := deviceHeartbeatTestSnapshot(t)
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	s := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f.store}
	req := AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionPoll, DeviceID: d.DeviceID, AgentID: agent}
	if _, handled, err := s.authorizeMatchingPoll(t.Context(), f.store, d.DeviceID, d.DeviceSecret, req); err != nil || handled {
		t.Fatal("missing local binding bypassed recovery", err)
	}
	if err := s.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthorizeDeviceCredential(t.Context(), d.DeviceID, "wrong", req); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatal("invalid secret", err)
	}
	snapshot.DeviceCredentials = nil
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthorizeDeviceCredential(t.Context(), d.DeviceID, d.DeviceSecret, req); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatal("revoked poll", err)
	}
}

package riidoaiserver

import (
	"bytes"
	"errors"
	"testing"
)

func TestDaemonRequestsReadOnlyCommittedCredentialsForAuthorization(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	snapshot, device, agent := deviceHeartbeatTestSnapshot(t)
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	s := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f.store}
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	for len(f.requests) > 0 {
		<-f.requests
	}
	for _, a := range []AuthorizationAction{AuthorizationActionRead, AuthorizationActionProviderStatusWrite, AuthorizationActionEventsWrite} {
		req := AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: a, DeviceID: device.DeviceID}
		if a == AuthorizationActionEventsWrite {
			req.AgentID = agent
		}
		p, err := s.AuthorizeDeviceCredential(t.Context(), device.DeviceID, device.DeviceSecret, req)
		if err != nil || p.PrincipalID != "heartbeat-owner" {
			t.Fatalf("authorization %v: %v", a, err)
		}
		if len(f.requests) != 1 {
			t.Fatal("expected one authoritative transaction")
		}
		body := (<-f.requests).body
		if !bytes.Contains(body, []byte("CURRENT")) || !bytes.Contains(body, []byte("PART#DEVICE_CREDENTIALS")) || bytes.Count(body, []byte("PART#")) != 1 {
			t.Fatalf("%v unnecessarily loaded all devices, daemons and agents", a)
		}
	}
	req := AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionRead, DeviceID: device.DeviceID}
	if _, err := s.AuthorizeDeviceCredential(t.Context(), device.DeviceID, "wrong", req); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatal("invalid secret accepted", err)
	}
	snapshot.DeviceCredentials = nil
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuthorizeDeviceCredential(t.Context(), device.DeviceID, device.DeviceSecret, req); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatal("stale credentials accepted", err)
	}
}

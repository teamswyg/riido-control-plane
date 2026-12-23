package riidoaiserver

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func TestDaemonRefreshUsesOneCommittedRead(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	snapshot, d, agent := deviceHeartbeatTestSnapshot(t)
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	s := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f.store}
	if err := s.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	srv := Server{devices: s, daemonRuntime: s}
	for len(f.requests) > 0 {
		<-f.requests
	}
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	for _, kind := range []string{"refresh", "poll"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			req := AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionPoll, DeviceID: d.DeviceID, AgentID: agent}
			if kind == "refresh" {
				ev, err := srv.daemonAssignmentBindings(ctx, d.DeviceID, d.DeviceSecret)
				if err != nil || len(ev.AgentIDs) != 1 || ev.AgentIDs[0] != agent || ev.ConnectedPrincipalCount != 1 {
					t.Fatalf("incorrect refresh: %v (%d agents %d owners)", err, len(ev.AgentIDs), ev.ConnectedPrincipalCount)
				}
			} else {
				p, err := s.AuthorizeDeviceCredential(ctx, d.DeviceID, d.DeviceSecret, req)
				if err != nil || p.PrincipalID != "heartbeat-owner" {
					t.Fatal("poll authorization", err)
				}
			}
			n := 0
			for len(f.requests) > 0 {
				body := (<-f.requests).body
				if bytes.Contains(body, []byte("TASK_THREADS")) {
					t.Fatal("loaded history")
				}
				if bytes.Contains(body, []byte("PART#DEVICE_CREDENTIALS")) {
					n++
				}
			}
			if n != 1 {
				t.Fatalf("credential transactions: %d", n)
			}
		})
	}
	snapshot.DeviceCredentials = nil
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	if _, err := srv.daemonAssignmentBindings(t.Context(), d.DeviceID, d.DeviceSecret); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatal("revoked credential", err)
	}
}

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

package riidoaiserver

import (
	"context"
	"errors"
	"testing"
)

func TestDeviceHeartbeatAuthorizationRejectsStaleOrMissingAuthority(t *testing.T) {
	for _, kind := range []string{"rotated secret", "removed agent", "missing snapshot", "cancelled read"} {
		t.Run(kind, func(t *testing.T) {
			snapshot, enrollment, agentID := deviceHeartbeatTestSnapshot(t)
			reader := &heartbeatAuthorizationSnapshotFixture{memoryAIAgentClientSnapshotStore: memoryAIAgentClientSnapshotStore{snapshot: snapshot, ok: true}}
			secret := enrollment.DeviceSecret
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			wantErr := ErrAuthorizationUnauthenticated
			switch kind {
			case "rotated secret":
				secret += "-old"
			case "removed agent":
				reader.snapshot.Agents = nil
				wantErr = ErrAuthorizationForbidden
			case "missing snapshot":
				reader.ok = false
			case "cancelled read":
				cancel()
				wantErr = context.Canceled
			}
			principal, err := authorizeDeviceHeartbeat(ctx, reader, enrollment.DeviceID, secret, AuthorizationRequest{
				Resource: AuthorizationResourceAgent, Action: AuthorizationActionHeartbeat, AgentID: agentID,
			})
			if !errors.Is(err, wantErr) || principal.PrincipalID != "" || principal.heartbeatBinding != nil {
				t.Fatalf("rejected authority returned principal=%q binding=%v err=%v", principal.PrincipalID, principal.heartbeatBinding != nil, err)
			}
		})
	}
}

func TestDeviceHeartbeatAuthorizationKeepsOtherActionsOnExistingPath(t *testing.T) {
	snapshot, enrollment, agentID := deviceHeartbeatTestSnapshot(t)
	base := NewDevelopmentAIAgentClientStore()
	if err := base.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	reader := &heartbeatAuthorizationSnapshotFixture{memoryAIAgentClientSnapshotStore: memoryAIAgentClientSnapshotStore{snapshot: snapshot, ok: true}}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base, snapshotStore: reader}
	principal, err := store.AuthorizeDeviceCredential(t.Context(), enrollment.DeviceID, enrollment.DeviceSecret, AuthorizationRequest{
		Resource: AuthorizationResourceAgent, Action: AuthorizationActionPoll, AgentID: agentID,
	})
	if err != nil || principal.PrincipalID != "heartbeat-owner" || principal.heartbeatBinding != nil || reader.heartbeatReads != 0 {
		t.Fatalf("non-heartbeat authority changed: principal=%q reads=%d err=%v", principal.PrincipalID, reader.heartbeatReads, err)
	}
}

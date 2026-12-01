package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

func TestDeviceHeartbeatAuthorizationDoesNotWaitForUnrelatedSnapshotWrite(t *testing.T) {
	snapshot, enrollment, agentID := deviceHeartbeatTestSnapshot(t)
	snapshots := &heartbeatAuthorizationSnapshotFixture{
		memoryAIAgentClientSnapshotStore: memoryAIAgentClientSnapshotStore{snapshot: snapshot, ok: true},
	}
	store := &PersistentAIAgentClientStore{
		DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(),
		snapshotStore:                 snapshots,
	}
	store.operationMu.Lock()
	defer store.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	principal, err := store.AuthorizeDeviceCredential(ctx, enrollment.DeviceID, enrollment.DeviceSecret, AuthorizationRequest{
		Resource: AuthorizationResourceAgent, Action: AuthorizationActionHeartbeat, AgentID: agentID,
	})
	if err != nil || principal.PrincipalID != "heartbeat-owner" {
		t.Fatalf("heartbeat authorization waited for unrelated snapshot work: principal=%q err=%v", principal.PrincipalID, err)
	}
	if snapshots.loads != 0 || snapshots.saves != 0 || snapshots.heartbeatReads != 1 {
		t.Fatalf("reads=%d saves=%d heartbeatReads=%d", snapshots.loads, snapshots.saves, snapshots.heartbeatReads)
	}
	if principal.heartbeatBinding == nil || principal.heartbeatBinding.AgentID != agentID {
		t.Fatal("heartbeat authorization lost the current binding")
	}
}

func deviceHeartbeatTestSnapshot(t *testing.T) (AIAgentClientSnapshot, EnrollDeviceResponse, string) {
	t.Helper()
	base := NewDevelopmentAIAgentClientStore()
	owner := AuthorizationResult{PrincipalID: "heartbeat-owner", WorkspaceID: "workspace-heartbeat"}
	enrollment := enrollTestDevice(t, t.Context(), base, owner, owner.WorkspaceID, "heartbeat-machine", "Heartbeat Mac")
	runtimeID := enrollment.DeviceID + ":cursor"
	syncTestRuntime(t, t.Context(), base, owner, enrollment.DeviceID, enrollment.DeviceID, runtimeID)
	agent, err := base.createAIAgent(t.Context(), owner, CreateAgentConfigurationRequest{
		Name: "Heartbeat Agent", RuntimeID: runtimeID, Visibility: AgentVisibilityPrivate,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := base.snapshot(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return snapshot, enrollment, agent.Agent.AgentID
}

type heartbeatAuthorizationSnapshotFixture struct {
	memoryAIAgentClientSnapshotStore
	heartbeatReads int
}

func (s *heartbeatAuthorizationSnapshotFixture) loadDeviceHeartbeatSnapshot(ctx context.Context) (AIAgentClientSnapshot, bool, error) {
	s.heartbeatReads++
	return s.snapshot, s.ok, ctx.Err()
}

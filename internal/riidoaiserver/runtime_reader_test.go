package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRuntimeReadersUseCommittedPresence(t *testing.T) {
	f := newRuntimePresenceScenario(t)
	f.request.UptimeSeconds = 600
	if _, err := f.writer.SyncAIAgentDaemonRuntimeSnapshot(t.Context(), f.principal, f.request); err != nil {
		t.Fatal(err)
	}
	reader, _ := newMembershipDynamoReplica(t, f.shared)
	check := func(ctx context.Context) {
		list, err := reader.ListAIAgentDeviceDaemons(ctx, f.principal, f.deviceID)
		if err != nil || len(list.Daemons) != 1 || list.Daemons[0].Availability != DaemonAvailabilityOnline || list.Daemons[0].UptimeSeconds != 600 {
			t.Errorf("live device reported stale or blocked: %+v %v", list, err)
		}
	}
	check(t.Context())
	reader.operationMu.Lock()
	defer reader.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	check(ctx)
	if _, err := reader.ListAIAgentDaemonAgentBindings(ctx, f.principal, f.deviceID); err != nil {
		t.Errorf("bindings blocked: %v", err)
	}
	if _, err := reader.ListAIAgentDaemonAgentBindings(ctx, AuthorizationResult{PrincipalID: "other"}, f.deviceID); !errors.Is(err, ErrAuthorizationForbidden) {
		t.Errorf("wrong owner: %v", err)
	}
	if _, err := reader.AuthorizeDeviceCredential(ctx, f.deviceID, "invalid", AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionRead, DeviceID: f.deviceID}); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Errorf("credential check blocked: %v", err)
	}
}

func TestDashboardCancellationOverridesOldWaitingSignal(t *testing.T) {
	history := AgentDashboardHistory{Runs: []AgentDashboardRun{{Assignment: Assignment{ID: "a", TaskID: "task", State: AssignmentCancelling}, Waiting: true}}}
	view := buildAgentDashboard(AgentClientRecord{}, history, map[string]AIAgentTaskContextComponent{"task": {ID: "task"}}, 1, time.Now())
	if view.Current == nil || view.Current.State != "cancelling" || view.ConfirmationCount != 0 {
		t.Fatalf("pending stop lost: %+v", view.Current)
	}
}

func TestDashboardExcludesExpiredStopFromActiveCount(t *testing.T) {
	now := time.Now().UTC()
	db := &runtimeFakeActiveLeaseOperationStore{activeFound: true, activeLease: AssignmentActiveLease{AgentID: "agent", ActiveAssignmentID: "stop", LeaseExpiresAt: now.Add(time.Second)}}
	state := newStoreState()
	applyAssignmentToState(&state, Assignment{ID: "stop", AgentID: "agent", TaskID: "task", State: AssignmentCancelling, CreatedAt: now.Add(-time.Hour), UpdatedAt: now})
	s := newStoreWithConfig(StoreConfig{Now: func() time.Time { return now }, OperationStore: db}, state)
	defer s.Close()
	read := func() AgentDashboardResponse {
		h, err := s.LoadAgentDashboardHistory(t.Context(), "agent")
		if err != nil {
			t.Fatal(err)
		}
		return buildAgentDashboard(AgentClientRecord{AgentID: "agent"}, h, map[string]AIAgentTaskContextComponent{"task": {ID: "task"}}, 1, now)
	}
	if v := read(); v.Current == nil || len(v.History) != 0 {
		t.Fatal("lost current cancellation")
	}
	now = now.Add(time.Second)
	if v := read(); v.Current != nil || len(v.History) != 1 || v.History[0].State != "cancelling" || v.History[0].EndedAt != nil || v.CompletedRuns != 0 {
		t.Fatalf("expired stop not preserved separately: current=%v history=%v", v.Current, v.History)
	}
}

func TestRuntimeHeartbeatBypassesWriterOnlyForUnchangedDevice(t *testing.T) {
	f := newRuntimePresenceScenario(t)
	f.writer.operationMu.Lock()
	defer f.writer.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	f.request.UptimeSeconds = 900
	response, err := f.writer.SyncAIAgentDaemonRuntimeSnapshot(ctx, f.principal, f.request)
	if err != nil || response.Daemon.UptimeSeconds != 900 {
		t.Fatalf("unchanged heartbeat blocked: %v", err)
	}
	reader, _ := newMembershipDynamoReplica(t, f.shared)
	list, err := reader.ListAIAgentDeviceDaemons(ctx, f.principal, f.deviceID)
	if err != nil || len(list.Daemons) != 1 || list.Daemons[0].UptimeSeconds != 900 {
		t.Fatal("heartbeat not visible across replicas")
	}
	f.request.PID++
	changed, stop := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer stop()
	if _, err = f.writer.SyncAIAgentDaemonRuntimeSnapshot(changed, f.principal, f.request); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("process change bypassed writer: %v", err)
	}
}

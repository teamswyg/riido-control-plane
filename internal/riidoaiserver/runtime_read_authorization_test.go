package riidoaiserver

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRuntimeAuthorizationReadsCurrentCredentialsWithoutWriter(t *testing.T) {
	snapshot, device, _ := deviceHeartbeatTestSnapshot(t)
	f := &heartbeatAuthorizationSnapshotFixture{memoryAIAgentClientSnapshotStore: memoryAIAgentClientSnapshotStore{snapshot: snapshot, ok: true}}
	s := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f}
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	req := AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionProviderStatusWrite, DeviceID: device.DeviceID}
	if _, err := s.AuthorizeDeviceCredential(ctx, device.DeviceID, device.DeviceSecret, req); err != nil {
		t.Fatal(err)
	}
	f.snapshot.DeviceCredentials = nil
	if _, err := s.AuthorizeDeviceCredential(ctx, device.DeviceID, device.DeviceSecret, req); !errors.Is(err, ErrAuthorizationUnauthenticated) {
		t.Fatal("revoked device accepted", err)
	}
}

func TestReceiptProjectionChecksVisibilityAndBindings(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	snapshot, device, agent := deviceHeartbeatTestSnapshot(t)
	owner := AuthorizationResult{PrincipalID: "heartbeat-owner", WorkspaceID: "workspace-heartbeat"}
	req := AssignAIAgentTaskRequest{AgentID: agent, RequestID: "request"}
	snapshot.TaskRequestReceipts = map[string]taskRequestReceipt{taskRequestReceiptKey(owner, "task", req): {AIAgentTaskActionResponse: AIAgentTaskActionResponse{AssignmentID: "a"}}}
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	s, err := OpenPersistentAIAgentClientStore(t.Context(), nil, f.store)
	if err != nil {
		t.Fatal(err)
	}
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if result, ok, err := s.FindTaskRequestReceipt(ctx, owner, "task", req); err != nil || !ok || result.AssignmentID != "a" {
		t.Fatalf("receipt %v %v", ok, err)
	}
	if _, _, err := s.FindTaskRequestReceipt(ctx, AuthorizationResult{PrincipalID: "other", WorkspaceID: owner.WorkspaceID}, "task", req); !errors.Is(err, ErrAIAgentNotFound) {
		t.Fatal("private agent exposed", err)
	}
	if result, err := s.ListAIAgentDaemonAgentBindings(ctx, owner, device.DeviceID); err != nil || len(result.Bindings) != 1 {
		t.Fatalf("bindings %v %v", len(result.Bindings), err)
	}
}

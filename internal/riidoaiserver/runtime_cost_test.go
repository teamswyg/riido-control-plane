package riidoaiserver

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

func TestRuntimeChangeSkipsConversationHistory(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), chunkedThreadSnapshotForTest(t)); err != nil {
		t.Fatal(err)
	}
	s, err := OpenPersistentAIAgentClientStore(t.Context(), nil, f.store)
	if err != nil {
		t.Fatal(err)
	}
	for len(f.requests) > 0 {
		<-f.requests
	}
	_, err = s.SyncAIAgentDaemonRuntimeSnapshot(t.Context(), AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}, DeviceRuntimeSnapshotSyncRequest{DeviceID: "device-a", DaemonID: "daemon", Runtimes: []RuntimeSnapshotRecord{{RuntimeID: "daemon:codex", Kind: RuntimeKindCodex}}})
	if err != nil {
		t.Fatal(err)
	}
	for len(f.requests) > 0 {
		req := <-f.requests
		if bytes.Contains(req.body, []byte(conversationChunkPK)) || bytes.Contains(req.body, []byte("PART#TASK_THREADS")) {
			t.Fatal("runtime registration fetched or rewrote history")
		}
	}
	loaded, ok, err := f.store.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !ok || len(loaded.TaskThreads["task"]) != 200 || len(loaded.Daemons) != 1 || len(loaded.Events) == 0 {
		t.Fatalf("partial update lost data: %v", err)
	}
}

func TestProjectionReusesVerifiedConversationChunks(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	want := chunkedThreadSnapshotForTest(t)
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), want); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []aiAgentReadProjection{agentReadProfiles, agentReadSync} {
		for pass := range 2 {
			for len(f.requests) > 0 {
				<-f.requests
			}
			snapshot, ok, err := f.store.loadReadProjection(t.Context(), kind)
			if err != nil || !ok || len(snapshot.TaskThreads["task"]) != 200 {
				t.Fatalf("kind %d: %v", kind, err)
			}
			if kind == agentReadSync && snapshot.TaskThreads["task"][0].Message != want.TaskThreads["task"][0].Message {
				t.Fatal("sync lost thread content")
			}
			if pass == 1 && len(f.requests) != 1 {
				t.Errorf("kind %d repeated read made %d requests, expected one fresh authority read", kind, len(f.requests))
			}
		}
	}
}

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

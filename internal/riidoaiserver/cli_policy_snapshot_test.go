package riidoaiserver

import (
	"context"
	"testing"
	"time"
)

func TestCLIInstallationPolicyDuringSnapshotWrite(t *testing.T) {
	f := newCoverageLifecycleFixture(t, "codex")
	f.link(t)
	reads := func() int {
		f.dynamo.mu.Lock()
		defer f.dynamo.mu.Unlock()
		return f.dynamo.requests[dynamoDBSnapshotTransactGetTarget]
	}
	before := reads()
	ctx, cancel := context.WithTimeout(t.Context(), 1500*time.Millisecond)
	defer cancel()
	f.devices.operationMu.Lock()
	// Release even if a regression makes the policy wait on this mutex.
	released := make(chan struct{})
	go func() { <-ctx.Done(); f.devices.operationMu.Unlock(); close(released) }()
	policy, err := f.operations.readCLIInstallationPolicy(ctx, f.cli.request.cliInstallationIdentity, f.devices)
	cancel()
	<-released
	if err != nil || policy.Decision != "allowed" || policy.CoverageID != f.enrollment.ExecutionCoverageGeneration {
		t.Fatalf("policy under unrelated writer: decision %q, err %v", policy.Decision, err)
	}
	if n := reads() - before; n != 1 {
		t.Fatalf("device reads %d, want a single consistent read", n)
	}
}

func TestCLIInstallationPolicyRequiresCurrentSnapshot(t *testing.T) {
	f := newCoverageLifecycleFixture(t, "codex")
	f.link(t)
	snapshot, ok, err := f.devices.snapshotStore.(deviceHeartbeatSnapshotReader).loadDeviceHeartbeatSnapshot(t.Context())
	if err != nil || !ok || len(snapshot.DeviceCredentials) != 1 {
		t.Fatal("missing device snapshot", err)
	}
	snapshots := &heartbeatAuthorizationSnapshotFixture{memoryAIAgentClientSnapshotStore: memoryAIAgentClientSnapshotStore{snapshot: snapshot, ok: true}}
	// The live in-memory store retains the original owner throughout.
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: f.devices.DevelopmentAIAgentClientStore, snapshotStore: snapshots}
	read := func(want string) {
		t.Helper()
		p, err := f.operations.readCLIInstallationPolicy(t.Context(), f.cli.request.cliInstallationIdentity, store)
		if want == "error" {
			if err == nil || p.Decision == "allowed" {
				t.Fatal("accepted unavailable authority")
			}
			return
		}
		if err != nil || p.Decision != want {
			t.Fatalf("decision=%q err=%v want=%q", p.Decision, err, want)
		}
	}
	read("allowed")
	original := snapshot.DeviceCredentials[0]
	record := &snapshots.snapshot.DeviceCredentials[0]
	record.OwnerPrincipalID = "different-owner"
	read("unknown")
	*record = original
	generation, err := newCoverageIdentity("cred_")
	if err != nil {
		t.Fatal(err)
	}
	record.CredentialGeneration = generation
	read("unknown")
	*record = original
	record.SecretHashSHA256 = "invalid"
	read("error")
	*record = original
	snapshots.ok = false
	read("error")
	snapshots.ok = true
	snapshots.snapshot.DeviceCredentials = nil
	read("unknown")
	snapshots.snapshot.DeviceCredentials = []AIAgentClientDeviceCredentialSnapshot{original}
	read("allowed")
	if snapshots.loads != 0 || snapshots.saves != 0 || snapshots.heartbeatReads != 7 {
		t.Fatalf("full loads=%d saves=%d policy reads=%d", snapshots.loads, snapshots.saves, snapshots.heartbeatReads)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := cliPolicyDeviceView(ctx, store); err == nil {
		t.Fatal("accepted canceled read")
	}
}

func TestCLIPolicyPreservesOtherOwnerReaders(t *testing.T) {
	base := NewDevelopmentAIAgentClientStore()
	persistent := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base, snapshotStore: &memoryAIAgentClientSnapshotStore{}}
	for _, owner := range []cliInstallationDeviceOwnerReader{base, persistent} {
		got, err := cliPolicyDeviceView(t.Context(), owner)
		if err != nil || got != owner {
			t.Fatalf("changed ordinary reader: %v", err)
		}
	}
}

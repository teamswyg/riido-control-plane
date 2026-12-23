package riidoaiserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCompactPresenceOnlyRenewsRegisteredProcess(t *testing.T) {
	f := newMembershipSharedDynamoFixture(t)
	writer, assignments := newMembershipDynamoReplica(t, f)
	principal := AuthorizationResult{PrincipalID: "test-owner", WorkspaceID: "test-workspace"}
	enroll := func() EnrollDeviceResponse {
		e, err := writer.EnrollDeviceCredential(t.Context(), principal, principal.WorkspaceID, EnrollDeviceRequest{DisplayName: "device", MachineID: "machine"})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	device := enroll()
	handler := NewServer(ServerConfig{AIAgentClient: writer, Assignment: assignments}).Handler()
	input := daemonPresenceRequest{DaemonID: "dev", PID: 23, StartedAt: time.Now().Add(-time.Minute), Profile: "production"}
	post := func(secret string, req daemonPresenceRequest, want int) {
		t.Helper()
		data, _ := json.Marshal(req)
		r := httptest.NewRequest(http.MethodPost, "/v1/daemon/runtime-presence", bytes.NewReader(data))
		r.Header.Set(deviceIDHeader, device.DeviceID)
		r.Header.Set(deviceSecretHeader, secret)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("status %d want %d: %s", w.Code, want, w.Body.String())
		}
	}
	post(device.DeviceSecret, input, 409)
	snapshot := DeviceRuntimeSnapshotSyncRequest{DeviceID: device.DeviceID, DaemonID: input.DaemonID, PID: input.PID, StartedAt: input.StartedAt, Profile: input.Profile, Runtimes: []RuntimeSnapshotRecord{{RuntimeID: "dev:codex", Kind: RuntimeKindCodex, Availability: RuntimeAvailabilityOnline, DetectionState: RuntimeDetectionStateDetected}}}
	if _, err := writer.SyncAIAgentDaemonRuntimeSnapshot(t.Context(), principal, snapshot); err != nil {
		t.Fatal(err)
	}
	post("bad", input, 401)
	other := input
	other.PID++
	post(device.DeviceSecret, other, 409)
	other = input
	other.StartedAt = other.StartedAt.Add(time.Second)
	post(device.DeviceSecret, other, 409)
	post(device.DeviceSecret, input, 204)
	native := writer.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	session := input.session(principal.PrincipalID, sha256Hex([]byte(device.DeviceSecret)))
	if ok, err := native.renewRuntimePresence(t.Context(), device.DeviceID, session, input, time.Now().Add(time.Minute)); ok || err != nil {
		t.Fatal("extended an expired session", err)
	}
	rotated := enroll()
	post(device.DeviceSecret, input, 401)
	post(rotated.DeviceSecret, input, 409)
}

package riidoaiserver

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeviceHeartbeatChecksCommittedBindingBeforeRefreshingLease(t *testing.T) {
	for _, mismatch := range []string{"none", "daemon", "device", "runtime"} {
		t.Run(mismatch, func(t *testing.T) {
			snapshot, enrollment, agentID := deviceHeartbeatTestSnapshot(t)
			reader := &heartbeatAuthorizationSnapshotFixture{memoryAIAgentClientSnapshotStore: memoryAIAgentClientSnapshotStore{snapshot: snapshot, ok: true}}
			devices := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: reader}
			devices.operationMu.Lock()
			defer devices.operationMu.Unlock()
			called := false
			server := Server{devices: devices, assignment: &handlerAssignmentStore{
				heartbeat: func(context.Context, string, AgentHeartbeatRequest) (AgentHeartbeatResponse, error) {
					called = true
					return AgentHeartbeatResponse{SchemaVersion: SchemaVersion}, nil
				},
			}}
			body := AgentHeartbeatRequest{DaemonID: enrollment.DeviceID, DeviceID: enrollment.DeviceID, RuntimeID: enrollment.DeviceID + ":cursor"}
			switch mismatch {
			case "daemon":
				body.DaemonID = "another-daemon"
			case "device":
				body.DeviceID = "another-device"
			case "runtime":
				body.RuntimeID = "another-runtime"
			}
			encoded, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(encoded))
			req.Header.Set(deviceIDHeader, enrollment.DeviceID)
			req.Header.Set(deviceSecretHeader, enrollment.DeviceSecret)
			resp := httptest.NewRecorder()
			server.handleAgentHeartbeat(resp, req, agentID)
			want := http.StatusForbidden
			if mismatch == "none" {
				want = http.StatusOK
			}
			if resp.Code != want || called != (mismatch == "none") {
				t.Fatalf("status=%d called=%v body=%s", resp.Code, called, resp.Body.String())
			}
		})
	}
}

package riidoaiserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDeviceHeartbeatUsesCommittedBindingWithStaleLocalRegistry(t *testing.T) {
	snapshot, enrollment, agentID := deviceHeartbeatTestSnapshot(t)
	reader := &heartbeatAuthorizationSnapshotFixture{memoryAIAgentClientSnapshotStore: memoryAIAgentClientSnapshotStore{snapshot: snapshot, ok: true}}
	devices := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: reader}
	now := time.Now().UTC()
	state := newStoreState()
	state.assignments["heartbeat-assignment"] = Assignment{
		ID: "heartbeat-assignment", TaskID: "heartbeat-task", AgentID: agentID,
		State: AssignmentRunning, UpdatedAt: now.Add(-time.Second),
	}
	assignments := newStoreWithConfig(StoreConfig{AgentRegistry: devices, Now: func() time.Time { return now }}, state)
	defer assignments.Close()
	body := AgentHeartbeatRequest{
		DaemonID: enrollment.DeviceID, DeviceID: enrollment.DeviceID, RuntimeID: enrollment.DeviceID + ":cursor",
		ActiveAssignmentIDs: []string{"heartbeat-assignment"},
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(encoded))
	req.Header.Set(deviceIDHeader, enrollment.DeviceID)
	req.Header.Set(deviceSecretHeader, enrollment.DeviceSecret)
	resp := httptest.NewRecorder()
	Server{devices: devices, assignment: assignments}.handleAgentHeartbeat(resp, req, agentID)
	var result AgentHeartbeatResponse
	if resp.Code != http.StatusOK || json.Unmarshal(resp.Body.Bytes(), &result) != nil || len(result.RefreshedAssignments) != 1 {
		t.Fatalf("current binding heartbeat status=%d body=%s", resp.Code, resp.Body.String())
	}
	if _, found := devices.LookupDaemonBinding(agentID); found {
		t.Fatal("request-scoped authorization mutated shared registry state")
	}
	if _, err := assignments.HeartbeatAgent(t.Context(), agentID, body); err == nil {
		t.Fatal("heartbeat without current device authorization bypassed the existing registry")
	}
}

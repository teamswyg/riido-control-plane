package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPAIAgentClientNewACPRuntimes(t *testing.T) {
	for _, kind := range []RuntimeKind{RuntimeKindGemini, RuntimeKindCopilot, RuntimeKindAntigravity, "gemini_google", "muse"} {
		t.Run(string(kind), func(t *testing.T) {
			f := newDeviceEnrollmentHTTPFixture(t)
			f.enrollAndRotateDeviceCredential()
			runtimeID := f.enrollment.DeviceID + ":" + string(kind)
			snapshot := httptest.NewRequest(http.MethodPost, "/v1/daemon/runtime-snapshot", strings.NewReader(fmt.Sprintf(`{"daemon_id":"daemon-enrolled","runtimes":[{"runtime_id":%q,"kind":%q,"requires_experimental_opt_in":true}]}`, runtimeID, kind)))
			snapshot.Header.Set(deviceIDHeader, f.enrollment.DeviceID)
			snapshot.Header.Set(deviceSecretHeader, f.enrollment.DeviceSecret)
			recorded := httptest.NewRecorder()
			f.server.ServeHTTP(recorded, snapshot)
			if recorded.Code != http.StatusAccepted {
				t.Fatalf("snapshot %d: %s", recorded.Code, recorded.Body.String())
			}
			body, err := json.Marshal(CreateAgentConfigurationRequest{Name: "Native ACP agent", Visibility: AgentVisibilityPrivate, RuntimeID: runtimeID})
			if err != nil {
				t.Fatal(err)
			}
			create := httptest.NewRequest(http.MethodPost, "/v2/client/workspaces/workspace-alpha/ai-agent/agents", strings.NewReader(string(body)))
			create.Header.Set(aiAgentTokenHeader, "ai-agent-token")
			result := httptest.NewRecorder()
			f.server.ServeHTTP(result, create)
			if result.Code != http.StatusCreated {
				t.Fatalf("create %d: %s", result.Code, result.Body.String())
			}
			var agent AgentClientRecordResponse
			if err = json.Unmarshal(result.Body.Bytes(), &agent); err != nil {
				t.Fatal(err)
			}
			if agent.Agent.RuntimeKind != kind || agent.Agent.RuntimeID != runtimeID {
				t.Fatalf("runtime binding mismatch: %+v", agent.Agent)
			}
		})
	}
}

package riidoaiserver

import (
	"context"
	"net/http"
	"testing"
	"time"
)

type delayedPolicyOwner struct {
	*DevelopmentAIAgentClientStore
}

func (s delayedPolicyOwner) cliInstallationDeviceOwner(ctx context.Context, id string) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(2100 * time.Millisecond):
		return s.DevelopmentAIAgentClientStore.cliInstallationDeviceOwner(ctx, id)
	}
}

func TestCLIInstallationPolicySlowOwnerRead(t *testing.T) {
	f := newCLIInstallationFixture(t)
	intent := f.intent(t)
	body := map[string]string{"schema_version": "riido-cli-installation-link-confirm.v1", "signature": f.signature(t, intent)}
	if w := f.post(t, "/v1/daemon/cli-installation-links/"+intent.IntentID+"/confirm", body, true); w.Code != http.StatusOK {
		t.Fatalf("confirm status=%d", w.Code)
	}
	server := NewServer(ServerConfig{Assignment: f.actor, AIAgentClient: f.devices, DeviceCredentials: delayedPolicyOwner{f.devices}, CLIInstallationService: f.service})
	f.handler = server.Handler()
	policy := map[string]string{"schema_version": cliInstallationPolicySchema, "installation_id": f.request.InstallationID, "resource": f.request.Resource, "client_id": f.request.ClientID, "key_fingerprint": f.request.KeyFingerprint}
	const path = "/v1/internal/cli-installations/policy"
	if w := f.post(t, path, policy, false); w.Code != http.StatusOK {
		t.Fatalf("policy after delayed owner read=%d", w.Code)
	}
	f.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
		defer cancel()
		server.Handler().ServeHTTP(w, r.WithContext(ctx))
	})
	if w := f.post(t, path, policy, false); w.Code != http.StatusGatewayTimeout {
		t.Fatalf("policy with shorter deadline=%d", w.Code)
	}
}

package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCommittedStreamStartsWithExplicitReset(t *testing.T) {
	fixture := newMembershipNativeScenario(t, "sync-reset")
	warm := httptest.NewRequest(http.MethodGet, fixture.base+"/events?sync=1&replay=1", nil)
	warm.Header.Set(aiAgentTokenHeader, fixture.token)
	fixture.handler.ServeHTTP(httptest.NewRecorder(), warm)
	fixture.client.operationMu.Lock()
	defer fixture.client.operationMu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, http.MethodGet, fixture.base+"/events?sync=1&replay=1", nil)
	req.Header.Set(aiAgentTokenHeader, fixture.token)
	rec := httptest.NewRecorder()
	fixture.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"event_type":"agent_snapshot_sync"`) || !strings.Contains(rec.Body.String(), `"reset":true`) {
		t.Fatalf("missing committed reset: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestCommittedSyncRequiresDurableRecoveryReader(t *testing.T) {
	f := newMembershipNativeScenario(t, "sync-uncovered")
	config := f.config
	config.Assignment = nil
	request := httptest.NewRequest(http.MethodGet, f.base+"/events?sync=1&replay=1", nil)
	request.Header.Set(aiAgentTokenHeader, f.token)
	recorder := httptest.NewRecorder()
	NewServer(config).Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || strings.Contains(recorder.Body.String(), `"protocol":"committed-v1"`) {
		t.Fatalf("uncovered server negotiated reliable sync: %d %s", recorder.Code, recorder.Body.String())
	}
}

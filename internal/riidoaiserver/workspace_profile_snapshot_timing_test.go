package riidoaiserver

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"testing"
	"time"
)

func TestWorkspaceProfileTimingAttributesNativeLoadAndReadQueueWait(t *testing.T) {
	fixture := newMembershipNativeScenario(t, "profile-phase-timing")
	// Keep the baseline reconciliation fresh while measuring profile-group
	// contention, even when the instrumented fixture takes over a second.
	fixture.config.AIAgentGlobalReconcileMinInterval = time.Hour
	fixture.handler = NewServer(fixture.config).Handler()
	request := func() (int, string) {
		req := httptest.NewRequest(http.MethodGet, fixture.base+"/tasks/assigned-agent-profiles", nil)
		req.Header.Set(aiAgentTokenHeader, fixture.token)
		rec := httptest.NewRecorder()
		fixture.handler.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	status, baseline := request()
	if status != http.StatusOK {
		t.Fatalf("baseline profile HTTP %d", status)
	}
	fixture.f.mu.Lock()
	fixture.f.beforeSnapshotRead = func() { time.Sleep(75 * time.Millisecond) }
	fixture.f.mu.Unlock()
	var output bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previous) })
	fixture.client.workspaceProfileReads.loadMu.Lock()
	timer := time.AfterFunc(600*time.Millisecond, fixture.client.workspaceProfileReads.loadMu.Unlock)
	defer timer.Stop()
	status, observed := request()
	if status != http.StatusOK || observed != baseline {
		t.Fatalf("profile HTTP %d, response parity %t", status, observed == baseline)
	}
	pattern := regexp.MustCompile("ai_agent_workspace_profile_snapshot_timing .*snapshot_ok=true .*operation_wait_ms=0 read_queue_wait_ms=([0-9]+) .*snapshot_items_ms=([0-9]+) ")
	match := pattern.FindStringSubmatch(output.String())
	if len(match) != 3 {
		t.Fatalf("missing native load/read queue wait timing: %s", output.String())
	}
	wait, err := strconv.Atoi(match[1])
	if err != nil || wait < 500 {
		t.Fatalf("read queue wait timing = %q", match[1])
	}
	items, err := strconv.Atoi(match[2])
	if err != nil || items < 75 {
		t.Fatalf("native items timing = %q", match[2])
	}
}

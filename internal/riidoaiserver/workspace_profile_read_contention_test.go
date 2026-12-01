package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkspaceProfileFullReadLeavesUnrelatedHistoryResponsive(t *testing.T) {
	fixture := newMembershipNativeScenario(t, "profiles-lock-witness")
	if err := fixture.client.ConfigureSnapshotCadence(time.Minute, 0); err != nil {
		t.Fatal(err)
	}
	get := func(ctx context.Context, path string) int {
		request := httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil)
		request.Header.Set(aiAgentTokenHeader, fixture.token)
		response := httptest.NewRecorder()
		fixture.handler.ServeHTTP(response, request)
		return response.Code
	}
	history := "/v3/client/workspaces/" + defaultAIAgentClientWorkspaceID + "/ai-agent/tasks/unrelated/threads"
	if status := get(t.Context(), history); status != http.StatusOK {
		t.Fatalf("unrelated baseline HTTP %d", status)
	}
	started, resume := make(chan struct{}), make(chan struct{})
	var release sync.Once
	var enabled atomic.Bool
	enabled.Store(true)
	fixture.f.mu.Lock()
	fixture.f.beforeFullSnapshotRead = func() {
		if enabled.Swap(false) {
			close(started)
			<-resume
		}
	}
	fixture.f.mu.Unlock()
	done := make(chan int, 1)
	go func() {
		done <- get(t.Context(), fixture.base+"/tasks/assigned-agent-profiles")
	}()
	defer func() {
		release.Do(func() { close(resume) })
		if status := <-done; status != http.StatusOK {
			t.Errorf("profile HTTP %d after release", status)
		}
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("profile did not reach a fresh native full-snapshot transaction")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	historyDone := make(chan int, 1)
	go func() { historyDone <- get(ctx, history) }()
	select {
	case status := <-historyDone:
		if status != http.StatusOK {
			t.Fatalf("history HTTP %d while profile snapshot was paused", status)
		}
	case <-time.After(5 * time.Second):
		cancel()
		<-historyDone
		t.Fatal("history did not return while the profile snapshot was paused")
	}
}

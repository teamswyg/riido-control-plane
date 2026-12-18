package riidoaiserver

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"
)

type recoveryTimingSnapshot struct{ AIAgentClientSnapshotStore }

func TestHistoryTimingReportsRecoveryOperationLockWait(t *testing.T) {
	now := fixedSnapshotTestNow()
	snapshot := snapshotTestRecord(now)
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
		t.Fatal(err)
	}
	base := NewDevelopmentAIAgentClientStore()
	if err := base.restoreSnapshot(snapshot); err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: base, snapshotStore: recoveryTimingSnapshot{fixture.store}, snapshotClock: func() time.Time { return now }}
	auth, err := NewStaticTokenAuthorizer([]StaticTokenCredential{{PrincipalID: "user-1", Token: "owner-token", Scopes: []string{"ai-agent:*"}}})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewServer(ServerConfig{Authorizer: auth, AIAgentClient: store}).Handler()
	request := func() (duration time.Duration, status int, body string) {
		req := httptest.NewRequest(http.MethodGet, v3HistoryErrorTestPath(), nil)
		req.Header.Set("Authorization", "Bearer owner-token")
		response := httptest.NewRecorder()
		start := time.Now()
		handler.ServeHTTP(response, req)
		return time.Since(start), response.Code, response.Body.String()
	}
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(previous) })
	_, status, original := request()
	if status != http.StatusOK {
		t.Fatalf("baseline status %d: %s", status, original)
	}

	store.operationMu.Lock()
	timer := time.AfterFunc(1100*time.Millisecond, store.operationMu.Unlock)
	defer timer.Stop()
	contended, status, observed := request()
	if contended < time.Second || status != http.StatusOK || observed != original {
		t.Fatalf("contended: %s, status %d, parity %t", contended, status, observed == original)
	}
	if !regexp.MustCompile(`ai_agent_thread_history_timing .*operation_wait_ms=([1-9][0-9]{3,})[[:space:]].*snapshot_reload_ms=[0-9]+[[:space:]].*snapshot_save_ms=0`).Match(logs.Bytes()) {
		t.Fatalf("history timing did not attribute the operation lock wait: %s", logs.String())
	}
}

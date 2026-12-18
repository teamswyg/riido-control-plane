package riidoaiserver

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestWorkspaceProfileReadSharesFreshDynamoDBSnapshot(t *testing.T) {
	now := fixedSnapshotTestNow()
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), snapshotTestRecord(now)); err != nil {
		t.Fatal(err)
	}
	for len(fixture.requests) > 0 {
		<-fixture.requests
	}
	auth, err := NewStaticTokenAuthorizer([]StaticTokenCredential{{PrincipalID: "user-1", Token: "owner-token", Scopes: []string{"ai-agent:*"}}})
	if err != nil {
		t.Fatal(err)
	}
	store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: fixture.store}
	handler := NewServer(ServerConfig{AIAgentClient: store, Authorizer: auth}).Handler()
	store.workspaceProfileReads.loadMu.Lock()
	locked := true
	defer func() {
		if locked {
			store.workspaceProfileReads.loadMu.Unlock()
		}
	}()
	const n = 6
	responses := make([]*httptest.ResponseRecorder, n)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := range responses {
		wg.Go(func() {
			<-start
			req := httptest.NewRequest(http.MethodGet, "/v2/client/workspaces/"+defaultAIAgentClientWorkspaceID+"/ai-agent/tasks/assigned-agent-profiles", nil)
			req.Header.Set("Authorization", "Bearer owner-token")
			responses[i] = httptest.NewRecorder()
			handler.ServeHTTP(responses[i], req)
		})
	}
	close(start)
	waitForWorkspaceProfileReaders(t, &store.workspaceProfileReads, n)
	store.workspaceProfileReads.loadMu.Unlock()
	locked = false
	wg.Wait()
	for _, response := range responses {
		if response.Code != http.StatusOK || response.Body.String() != responses[0].Body.String() {
			t.Fatalf("profile responses differ or failed: status=%d", response.Code)
		}
	}
	var reads int
	for len(fixture.requests) > 0 {
		if (<-fixture.requests).header.Get("X-Amz-Target") == dynamoDBSnapshotTransactGetTarget {
			reads++
		}
	}
	t.Logf("six concurrent HTTP responses were identical, full snapshot transaction reads=%d", reads)
	if reads != 1 {
		t.Fatalf("concurrent profiles used %d complete snapshot transactions, want 1", reads)
	}
}

package riidoaiserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type conversationMemoryTransport struct {
	handler http.Handler
}

func (f conversationMemoryTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	defer r.Body.Close()
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	response := httptest.NewRecorder()
	f.handler.ServeHTTP(response, r)
	return response.Result(), nil
}

func newConversationMemoryStore(t *testing.T, now time.Time, handler http.Handler, metrics *AIAgentClientPersistenceMetrics) *DynamoDBAIAgentClientSnapshot {
	t.Helper()
	provider, err := NewStaticAWSCredentialsProvider("example-key", "example-secret", "")
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewDynamoDBAIAgentClientSnapshot(DynamoDBAIAgentClientSnapshotConfig{
		Region:              "us-east-1",
		TableName:           "example-snapshots",
		Endpoint:            "https://snapshot.example.invalid",
		HTTPClient:          &http.Client{Transport: conversationMemoryTransport{handler: handler}},
		CredentialsProvider: provider,
		Now:                 func() time.Time { return now },
		Metrics:             metrics,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func newConversationMemoryFixture(t *testing.T) *snapshotDynamoDBFixture {
	t.Helper()
	fixture := &snapshotDynamoDBFixture{
		requests: make(chan capturedDynamoDBRequest, 256),
		items:    map[string]map[string]map[string]string{},
	}
	fixture.store = newConversationMemoryStore(t, fixedSnapshotTestNow(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fixture.handle(t, w, r)
	}), nil)
	return fixture
}

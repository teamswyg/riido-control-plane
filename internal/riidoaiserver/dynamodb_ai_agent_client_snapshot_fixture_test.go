package riidoaiserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type snapshotDynamoDBFixture struct {
	requests              chan capturedDynamoDBRequest
	mu                    sync.Mutex
	items                 map[string]map[string]map[string]string
	server                *httptest.Server
	store                 *DynamoDBAIAgentClientSnapshot
	metrics               *AIAgentClientPersistenceMetrics
	failMembershipCommit  bool
	failConversationChunk bool
}

func newSnapshotDynamoDBFixture(t *testing.T, now time.Time, items map[string]map[string]map[string]string, metrics *AIAgentClientPersistenceMetrics) *snapshotDynamoDBFixture {
	t.Helper()
	if items == nil {
		items = map[string]map[string]map[string]string{}
	}
	fixture := &snapshotDynamoDBFixture{
		requests: make(chan capturedDynamoDBRequest, 256),
		items:    items,
		metrics:  metrics,
	}
	fixture.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fixture.handle(t, w, r)
	}))
	fixture.store = newSnapshotDynamoDBStore(t, now, fixture.server.URL, metrics)
	return fixture
}

func (f *snapshotDynamoDBFixture) handle(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	if f.failConversationChunk && r.Header.Get("X-Amz-Target") == dynamoDBPutItemTarget {
		// Reject before consuming the body. A failed parallel stage cancels its
		// siblings, which can legitimately leave an interrupted request body.
		http.Error(w, `{"__type":"InternalServerError"}`, http.StatusInternalServerError)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		t.Errorf("read request body: %v", err)
	}
	f.requests <- capturedDynamoDBRequest{method: r.Method, header: r.Header.Clone(), body: body}
	switch r.Header.Get("X-Amz-Target") {
	case dynamoDBPutItemTarget:
		f.put(t, body, w)
	case dynamoDBTransactWriteTarget:
		f.membershipCommit(t, body, w)
	case dynamoDBSnapshotTransactGetTarget:
		f.membershipRead(t, body, w)
	case dynamoDBQueryTarget:
		f.query(w)
	default:
		t.Errorf("target = %q", r.Header.Get("X-Amz-Target"))
		_, _ = w.Write([]byte(`{}`))
	}
}

func (f *snapshotDynamoDBFixture) close() {
	_ = f.store.Close()
	f.server.Close()
}

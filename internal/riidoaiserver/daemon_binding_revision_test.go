package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestOneRemoteReaderForManyIdleStreams(t *testing.T) {
	hashes := map[string]string{}
	for _, key := range agentReadParts(agentReadRuntime) {
		hashes[key] = "committed"
	}
	manifest, _ := json.Marshal(hashes)
	var queries atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".GetItem"):
			fmt.Fprintf(w, `{"Item":{"part_hashes_json":{"S":%q}}}`, manifest)
		case strings.HasSuffix(r.Header.Get("X-Amz-Target"), ".Query"):
			queries.Add(1)
			fmt.Fprint(w, `{"Items":[{"sk":{"S":"durable-event"},"operation_agent_id":{"S":"agent-42"},"assignment_state":{"S":"queued"}}]}`)
		default:
			t.Error("unexpected request")
			http.Error(w, "unexpected", http.StatusBadRequest)
		}
	}))
	defer srv.Close()
	native := newAssignmentOperationStoreHarnessStore(t, dynamoDBAssignmentOperationStoreHarnessConfig{AccessKeyID: "AKID", TableName: "fixture"}, srv.URL)
	defer native.Close()
	devices := newSnapshotDynamoDBStore(t, time.Now(), srv.URL, nil)
	defer devices.Close()
	store := NewStoreWithConfig(StoreConfig{OperationStore: native})
	defer store.Close()
	client := &PersistentAIAgentClientStore{snapshotStore: devices}
	server := Server{devices: client, daemonRuntime: client}
	var wakes []<-chan struct{}
	start := time.Now()
	for i := range 100 {
		wake, release, err := store.WatchAssignmentChanges(t.Context(), []string{fmt.Sprintf("agent-%d", i)})
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		server.streamHub(store)
		wakes = append(wakes, wake)
	}
	select {
	case <-wakes[42]:
	case <-time.After(4 * time.Second):
		t.Fatal("missed remote assignment")
	}
	for _, wake := range wakes {
		select {
		case <-wake:
			t.Fatal("unrelated wake")
		default:
		}
	}
	if queries.Load() != 1 || store.assignmentChanges.bindingVersion() == "" {
		t.Fatal("expected one journal query and a valid binding revision")
	}
	t.Logf("100 streams, %d journal query, one wake in %v", queries.Load(), time.Since(start))
}

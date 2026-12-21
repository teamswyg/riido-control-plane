package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestPresenceReadBatchesAndChecksIdentities(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-Amz-Target") != dynamoDBSnapshotTransactGetTarget {
			t.Error("expected transactional read")
		}
		var req struct {
			TransactItems []struct{ Get membershipDynamoAction }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Error(err)
			return
		}
		responses := make([]any, len(req.TransactItems))
		for i, op := range req.TransactItems {
			key := op.Get.Key["pk"]["S"]
			if key == "missing" {
				continue
			}
			if key == "wrong" {
				key = "another-device"
			}
			body := `{"Fingerprint":"test"}`
			if key == "invalid" {
				body = "{"
			}
			responses[i] = map[string]any{"Item": map[string]map[string]string{"pk": {"S": key}, "sk": {"S": "CURRENT"}, "record_json": {"S": body}}}
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"Responses": responses}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	db := newSnapshotDynamoDBStore(t, time.Now(), server.URL, nil)
	defer db.Close()
	keys := []string{"missing", "wrong", "invalid", "key-0"}
	for i := range 13 {
		keys = append(keys, fmt.Sprintf("key-%d", i))
	}
	got := db.loadRuntimePresences(t.Context(), keys)
	if len(got) != 13 || calls.Load() != 2 {
		t.Fatalf("valid records=%d calls=%d", len(got), calls.Load())
	}
	for i := range 13 {
		key := fmt.Sprintf("key-%d", i)
		if got[key].Key != key {
			t.Fatal(key)
		}
	}
}

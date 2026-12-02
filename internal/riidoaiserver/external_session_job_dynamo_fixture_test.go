package riidoaiserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func jobDynamoFixture(t *testing.T, job externalSessionJob, created dynamoDBTransactWriteItem) (string, func(bool), func() int) {
	t.Helper()
	initial := created.Put.Item
	item := initial
	var lock sync.Mutex
	contend := false
	mutations := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lock.Lock()
		defer lock.Unlock()
		w.Header().Set("Content-Type", "application/x-amz-json-1.0")
		switch r.Header.Get("X-Amz-Target") {
		case dynamoDBGetItemTarget:
			_ = json.NewEncoder(w).Encode(map[string]any{"Item": item})
		case dynamoDBTransactWriteTarget:
			var tx struct{ TransactItems []dynamoDBTransactWriteItem }
			if err := json.NewDecoder(r.Body).Decode(&tx); err != nil || len(tx.TransactItems) != 1 {
				t.Error("invalid transaction")
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			put := tx.TransactItems[0].Put
			if put == nil || put.ConditionExpression != "revision = :expected" || put.ExpressionAttributeValues[":expected"]["S"] != item["revision"]["S"] {
				t.Error("missing revision guard")
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if contend {
				job.State = "applying"
				job.Revision = "claimed"
				claimed, _ := externalSessionJobPut("assignments", "initial", job)
				item = claimed.Put.Item
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"__type":"TransactionCanceledException"}`))
				return
			}
			mutations++
			item = put.Item
			_, _ = w.Write([]byte("{}"))
		default:
			t.Errorf("unexpected dynamo request %s", r.Header.Get("X-Amz-Target"))
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	return server.URL, func(race bool) { lock.Lock(); defer lock.Unlock(); contend = race; item = initial }, func() int { lock.Lock(); defer lock.Unlock(); return mutations }
}

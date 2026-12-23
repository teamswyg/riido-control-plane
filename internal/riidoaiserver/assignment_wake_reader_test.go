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

func TestCrossReplicaHintsScopedAndCoalesced(t *testing.T) {
	var truncated atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var q struct {
			Limit                                        int
			ProjectionExpression, KeyConditionExpression string
			ConsistentRead                               bool
		}
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil || !q.ConsistentRead || q.Limit != 16 || q.ProjectionExpression != "sk, operation_agent_id, assignment_state" || q.KeyConditionExpression != "pk = :pk AND sk >= :start" {
			t.Error("unbounded journal request")
		}
		page := ""
		if truncated.Load() {
			page = `,"LastEvaluatedKey":{"sk":{"S":"more"}}`
		}
		fmt.Fprintf(w, `{"Items":[{"sk":{"S":"k1"},"operation_agent_id":{"S":"a"},"assignment_state":{"S":"queued"}},{"sk":{"S":"k2"},"operation_agent_id":{"S":"b"},"assignment_state":{"S":"running"}}]%s}`, page)
	}))
	defer srv.Close()
	db := newAssignmentOperationStoreHarnessStore(t, dynamoDBAssignmentOperationStoreHarnessConfig{AccessKeyID: "AKID", TableName: "fixture"}, srv.URL)
	defer db.Close()
	h := newAssignmentChangeHub()
	a, stop := h.subscribe([]string{"a"})
	defer stop()
	b, stopB := h.subscribe([]string{"b"})
	defer stopB()
	hints, err := db.recentAssignmentHints(t.Context(), &AWSCredentials{}, time.Now().Add(-3*time.Second))
	if err != nil || len(hints) != 1 {
		t.Fatal(err, hints)
	}
	h.signalNewHints(nil, hints)
	select {
	case <-a:
	default:
		t.Fatal("missing remote wake")
	}
	h.signalNewHints(hints, hints)
	select {
	case <-a:
		t.Fatal("replayed hint")
	case <-b:
		t.Fatal("unrelated stream woke")
	default:
	}
	truncated.Store(true)
	if _, err = db.recentAssignmentHints(t.Context(), &AWSCredentials{}, time.Now()); err == nil {
		t.Fatal("partial response disabled normal repair")
	}
}

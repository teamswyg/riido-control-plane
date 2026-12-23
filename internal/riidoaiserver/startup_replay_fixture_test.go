package riidoaiserver

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func replayImageServer(t *testing.T, all []map[string]map[string]string, last AssignmentOperationRecord) (*httptest.Server, *atomic.Int32, *atomic.Bool) {
	t.Helper()
	var gets atomic.Int32
	var broken atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var query struct {
			ProjectionExpression string
			TransactItems        []struct {
				Get struct{ Key map[string]map[string]string }
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&query); err != nil {
			t.Error(err)
			return
		}
		if len(query.TransactItems) > 0 {
			gets.Add(int32(len(query.TransactItems)))
			if len(query.TransactItems) != 1 || dynamoDBStringValue(query.TransactItems[0].Get.Key, "sk") != assignmentOperationSortKey(last) {
				t.Error("wrong winner")
				return
			}
			if broken.Load() {
				_, _ = w.Write([]byte(`{"Responses":[{}]}`))
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"Responses": []any{map[string]any{"Item": all[0]}}})
			return
		}
		if query.ProjectionExpression == "" || strings.Contains(query.ProjectionExpression, "assignment_json") {
			t.Error("unbounded history payload")
		}
		rows := make([]map[string]map[string]string, len(all))
		for i, item := range all {
			rows[i] = maps.Clone(item)
			delete(rows[i], "assignment_json")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"Items": rows})
	}))
	return srv, &gets, &broken
}

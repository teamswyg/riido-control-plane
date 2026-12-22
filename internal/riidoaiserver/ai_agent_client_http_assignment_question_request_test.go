package riidoaiserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func assignmentQuestionHTTPRequest(t *testing.T, handler http.Handler, method, path string, body any, wantStatus int, destination any) {
	t.Helper()
	var encoded []byte
	if body != nil {
		var err error
		encoded, err = json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(encoded))
	req.Header.Set(aiAgentTokenHeader, "example-token")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != wantStatus {
		t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, resp.Code, wantStatus, resp.Body)
	}
	if destination != nil {
		if err := json.Unmarshal(resp.Body.Bytes(), destination); err != nil {
			t.Fatalf("%s %s: decode response: %v", method, path, err)
		}
	}
}

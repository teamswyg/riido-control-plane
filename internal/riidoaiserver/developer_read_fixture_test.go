package riidoaiserver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func developerReadFixture(t *testing.T) (Server, *DeveloperReadVerifier, *DevelopmentAIAgentClientStore) {
	t.Helper()
	v, err := NewDeveloperReadVerifier("https://monolith.example.test", "https://cp.example.test", strings.Repeat("d", 32))
	if err != nil {
		t.Fatal(err)
	}
	store := NewDevelopmentAIAgentClientStore()
	return NewServer(ServerConfig{AIAgentClient: store, DeveloperReads: v}), v, store
}

func developerReadSigned(t *testing.T, v *DeveloperReadVerifier, r *http.Request, user string, admin bool, mutate func(*developerReadClaims)) string {
	t.Helper()
	target, _ := developerReadTargetFromRequest(r)
	digest := sha256.Sum256([]byte(r.Method + "\n" + r.URL.RequestURI()))
	now := v.now().Unix()
	claims := developerReadClaims{developerReadSchema, v.issuer, v.resource, user, "mcp", target.workspace, target.task, target.purpose(), hex.EncodeToString(digest[:]), admin, now, now + 30}
	if mutate != nil {
		mutate(&claims)
	}
	raw, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, []byte(v.key))
	_, _ = mac.Write([]byte(developerReadTokenPrefix + payload))
	return developerReadTokenPrefix + payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func developerReadResponse(t *testing.T, s Server, v *DeveloperReadVerifier, path, user string, admin bool) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.Header.Set("Authorization", "Bearer "+developerReadSigned(t, v, r, user, admin, nil))
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

const developerReadTestBase = "/v1/developer/workspaces/workspace-dev-riid/tasks/task-read"

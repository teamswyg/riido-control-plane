package riidoaiserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeveloperReadSignatureAndExactAuthority(t *testing.T) {
	s, v, _ := developerReadFixture(t)
	for name, mutate := range map[string]func(*developerReadClaims){
		"issuer":     func(c *developerReadClaims) { c.Issuer = "https://other.test" },
		"audience":   func(c *developerReadClaims) { c.Resource = "https://other.test" },
		"workspace":  func(c *developerReadClaims) { c.WorkspaceID = "other" },
		"task":       func(c *developerReadClaims) { c.TaskID = "other" },
		"purpose":    func(c *developerReadClaims) { c.Purpose = "thread_history" },
		"path":       func(c *developerReadClaims) { c.TargetHash = "wrong" },
		"surface":    func(c *developerReadClaims) { c.Surface = "cli" },
		"expired":    func(c *developerReadClaims) { c.IssuedAt -= 31; c.ExpiresAt = c.IssuedAt + 30 },
		"future":     func(c *developerReadClaims) { c.IssuedAt += 60; c.ExpiresAt = c.IssuedAt + 30 },
		"long-lived": func(c *developerReadClaims) { c.ExpiresAt = c.IssuedAt + 31 },
	} {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, developerReadTestBase+"/agents", nil)
			r.Header.Set("Authorization", "Bearer "+developerReadSigned(t, v, r, "user-3", false, mutate))
			w := httptest.NewRecorder()
			s.Handler().ServeHTTP(w, r)
			if w.Code != 403 {
				t.Fatalf("invalid assertion = %d", w.Code)
			}
		})
	}
	r := httptest.NewRequest(http.MethodGet, developerReadTestBase+"/agents", nil)
	token := developerReadSigned(t, v, r, "user-3", false, nil)
	for _, path := range []string{developerReadTestBase + "/agents?cursor=1", developerReadTestBase + "/agents/agent-public-openclaw", developerReadTestBase + "/threads"} {
		r = httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal("token reused for another request", w.Code)
		}
	}
	for _, header := range []string{"Origin", "Cookie", aiAgentTokenHeader} {
		r = httptest.NewRequest(http.MethodGet, developerReadTestBase+"/agents", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set(header, "ambiguous")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatal("ambiguous credential accepted", header, w.Code)
		}
	}
	r = httptest.NewRequest(http.MethodGet, developerReadTestBase+"/agents", nil)
	r.Header.Set("Authorization", "Bearer "+token+"x")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("tampered signature accepted")
	}
}

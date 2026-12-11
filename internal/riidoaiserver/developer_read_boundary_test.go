package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeveloperReadNeverFallsBackOrAuthorizesWrites(t *testing.T) {
	s, v, _ := developerReadFixture(t)
	calls := 0
	s.config.Authorizer = authorizationFunc(func(context.Context, string, AuthorizationRequest) (AuthorizationResult, error) {
		calls++
		return AuthorizationResult{PrincipalID: "user-1"}, nil
	})
	r := httptest.NewRequest(http.MethodGet, developerReadTestBase+"/agents", nil)
	token := developerReadSigned(t, v, r, "user-3", false, nil)
	for _, method := range []string{"POST", "DELETE", "PATCH"} {
		r := httptest.NewRequest(method, developerReadTestBase+"/agents", nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		if w.Code < 400 {
			t.Fatal("read ticket authorized a write")
		}
	}
	r.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	_, ok := s.authorizeRequest(w, r, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionCreate, WorkspaceID: "workspace-dev-riid"})
	if ok || calls != 0 {
		t.Fatal("developer ticket reached generic authorization")
	}
	s.config.DeveloperReads = nil
	if w := developerReadResponse(t, s, v, developerReadTestBase+"/agents", "user-3", false); w.Code != 503 {
		t.Fatal("disabled verifier did not fail closed", w.Code)
	}
}

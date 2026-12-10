package riidoaiserver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
)

func (v *DeveloperReadVerifier) verify(r *http.Request, target developerReadTarget) (AuthorizationResult, bool) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 || !strings.HasPrefix(values[0], "Bearer "+developerReadTokenPrefix) || len(values[0]) > 4096 ||
		len(r.Header.Values(aiAgentTokenHeader)) != 0 || len(r.Header.Values(deviceIDHeader)) != 0 || len(r.Header.Values(deviceSecretHeader)) != 0 ||
		r.Header.Get("Cookie") != "" || r.Header.Get("Origin") != "" || r.Header.Get("Upgrade") != "" {
		return AuthorizationResult{}, false
	}
	token := strings.TrimPrefix(values[0], "Bearer "+developerReadTokenPrefix)
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return AuthorizationResult{}, false
	}
	mac := hmac.New(sha256.New, []byte(v.key))
	_, _ = mac.Write([]byte(developerReadTokenPrefix + parts[0]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		return AuthorizationResult{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	var claims developerReadClaims
	if err != nil || len(raw) > 2048 || json.Unmarshal(raw, &claims) != nil {
		return AuthorizationResult{}, false
	}
	now := v.now().Unix()
	digest := sha256.Sum256([]byte(r.Method + "\n" + r.URL.RequestURI()))
	if claims.Schema != developerReadSchema || claims.Issuer != v.issuer || claims.Resource != v.resource ||
		!cliAgentReadID(claims.PrincipalID) || claims.WorkspaceID != target.workspace || claims.TaskID != target.task || claims.Purpose != target.purpose() ||
		(claims.Surface != "mcp" && claims.Surface != "open_api") || claims.TargetHash != hex.EncodeToString(digest[:]) ||
		claims.IssuedAt <= 0 || claims.IssuedAt > now+2 || claims.ExpiresAt <= now || claims.ExpiresAt <= claims.IssuedAt || claims.ExpiresAt-claims.IssuedAt > 30 {
		return AuthorizationResult{}, false
	}
	principal := AuthorizationResult{PrincipalID: claims.PrincipalID, WorkspaceID: claims.WorkspaceID}
	if claims.Admin {
		principal.Roles = []AgentCatalogRole{AgentCatalogRoleAdmin}
	}
	return principal, true
}

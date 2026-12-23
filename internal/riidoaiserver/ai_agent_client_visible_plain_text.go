package riidoaiserver

import "strings"

var clientVisibleRewriteLowerMarkers = []string{
	"/users", "/private/var", "/var/folders", "/tmp/",
	"approval", "permission", "allow /", "bash)", "write)",
	"token", "quota", "credit", "cloud ai", "context ",
	"authenticate", "authentication", "credentials", "api error: 401",
	"권한", "승인", "터미널에서 직접", "go 명령", "토큰", "크레딧",
}

func clientVisibleTaskThreadTextIsPlain(message string) bool {
	lower := strings.ToLower(message)
	if clientVisibleTaskThreadTextNeedsRewrite(message, lower) {
		return false
	}
	return clientVisibleLocalizedTaskThreadText(message) == message
}

func clientVisibleTaskThreadTextNeedsRewrite(message, lower string) bool {
	// Ordinary markdown cannot match a local-path rule without one of
	// the path markers below. Keep log removal, broken inline code, and
	// approval detection for messages that used to take the slow path.
	if strings.Contains(message, "<") || (strings.ContainsAny(message, ">[]()`") &&
		(strings.Contains(message, "로컬 파일") || strings.Contains(lower, "click allow"))) {
		return true
	}
	for _, marker := range clientVisibleRewriteLowerMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

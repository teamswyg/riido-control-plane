package riidoaiserver

import (
	"net/http"
	"strconv"
	"strings"
)

type developerReadTarget struct {
	workspace, task, kind, id string
	page                      int
}

func (target developerReadTarget) purpose() string {
	if target.kind == "agents" {
		return "agent_directory"
	}
	return "thread_history"
}

func developerReadTargetFromRequest(r *http.Request) (developerReadTarget, bool) {
	parts := strings.Split(r.URL.Path, "/")
	if r.Method != http.MethodGet || r.URL.RawPath != "" || r.URL.ForceQuery || (len(parts) != 8 && len(parts) != 9) ||
		parts[0] != "" || parts[1] != "v1" || parts[2] != "developer" || parts[3] != "workspaces" || parts[5] != "tasks" ||
		!cliAgentReadID(parts[4]) || !cliAgentReadID(parts[6]) || (parts[7] != "agents" && parts[7] != "threads") {
		return developerReadTarget{}, false
	}
	target := developerReadTarget{workspace: parts[4], task: parts[6], kind: parts[7]}
	if len(parts) == 9 {
		if !cliAgentReadID(parts[8]) {
			return developerReadTarget{}, false
		}
		target.id = parts[8]
	}
	if r.URL.RawQuery != "" {
		if target.kind == "agents" && target.id != "" || !strings.HasPrefix(r.URL.RawQuery, "cursor=") {
			return developerReadTarget{}, false
		}
		raw := strings.TrimPrefix(r.URL.RawQuery, "cursor=")
		page, err := strconv.Atoi(raw)
		if err != nil || page < 0 || page > 1000000 || strconv.Itoa(page) != raw {
			return developerReadTarget{}, false
		}
		target.page = page
	}
	return target, true
}

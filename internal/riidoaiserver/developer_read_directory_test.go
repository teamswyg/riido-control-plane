package riidoaiserver

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestDeveloperReadDirectoryVisibilityPaginationAndNoRuns(t *testing.T) {
	s, v, store := developerReadFixture(t)
	for i := range 52 {
		agent := store.agents["agent-public-openclaw"]
		agent.AgentID = fmt.Sprintf("visible-%02d", i)
		store.agents[agent.AgentID] = agent
	}
	prechecks := 0
	s.config.AgentMentionPrecheck = func(context.Context, Assignment, string) ([]string, error) { prechecks++; return nil, nil }
	seen := map[string]bool{}
	for _, suffix := range []string{"", "?cursor=1"} {
		w := developerReadResponse(t, s, v, developerReadTestBase+"/agents"+suffix, "user-3", false)
		var data struct {
			Agents []AgentDirectoryEntry `json:"agents"`
			Total  int                   `json:"total"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &data) != nil || data.Total != 53 {
			t.Fatal("public directory", w.Code, w.Body.String())
		}
		for _, agent := range data.Agents {
			if seen[agent.AgentID] {
				t.Fatal("duplicate page entry")
			}
			seen[agent.AgentID] = true
		}
	}
	if len(seen) != 53 || prechecks != 0 || len(store.taskThreads["task-read"]) != 0 {
		t.Fatal("read created work or lost pagination")
	}
	for _, id := range []string{"agent-private-cursor", "missing"} {
		if w := developerReadResponse(t, s, v, developerReadTestBase+"/agents/"+id, "user-3", false); w.Code != 404 {
			t.Fatal("private existence leaked", w.Code)
		}
	}
	if w := developerReadResponse(t, s, v, developerReadTestBase+"/agents/agent-owned-codex", "user-1", false); w.Code != 200 {
		t.Fatal("owner denied", w.Code)
	}
	if w := developerReadResponse(t, s, v, developerReadTestBase+"/agents/agent-private-cursor", "user-3", true); w.Code != 200 {
		t.Fatal("workspace admin denied", w.Code)
	}
}

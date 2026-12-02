package riidoaiserver

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"unicode/utf8"
)

func (v runInput) digest() string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func (q runRequest) valid() bool {
	t := q.SessionWriteTarget
	if !cliInstallationID(t.WorkspaceID) || !cliInstallationID(t.TaskID) || !cliInstallationID(t.ThreadID) || !cliInstallationID(q.Input.RunID) || q.Input.digest() != t.ContentDigest || !(externalSessionRequest{externalSessionHeartbeat, t.IdempotencyKey, t.LeaseID}).valid() {
		return false
	}
	switch t.Action {
	case "run-step-start", "run-step-done":
		return q.Input.IfVersion == nil && q.Input.Entries == nil && strings.TrimSpace(q.Input.Title) != "" && utf8.ValidString(q.Input.Title) && len(q.Input.Title) <= 240
	case "run-brief-put":
		if q.Input.IfVersion == nil || *q.Input.IfVersion < 0 || len(q.Input.Entries) > 24 || q.Input.Title != "" {
			return false
		}
		size := 0
		seen := map[string]bool{}
		for _, e := range q.Input.Entries {
			k := e.SourceID + "\x00" + e.Kind
			if seen[k] || !cliInstallationID(e.SourceID) || (e.Kind != "decision" && e.Kind != "inference") || strings.TrimSpace(e.Text) == "" || !utf8.ValidString(e.Text) || len(e.Text) > 2048 {
				return false
			}
			seen[k] = true
			size += len(e.Text)
		}
		return size <= 8192
	}
	return false
}

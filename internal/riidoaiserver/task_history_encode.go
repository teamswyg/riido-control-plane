package riidoaiserver

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"slices"
)

func (c *taskHistoryCache) encode(name string, value any, previous string) (dynamoDBAIAgentClientSnapshotPart, error) {
	switch rows := value.(type) {
	case map[string][]AIAgentTaskThreadRecord:
		if len(rows) > 1 {
			return encodeTaskHistory(c, name, rows, previous)
		}
	case map[string][]AIAgentTaskThreadHistoryMessage:
		if len(rows) > 1 {
			return encodeTaskHistory(c, name, rows, previous)
		}
	}
	return encodeChangedSnapshotPart(name, value, previous)
}

// Keep the canonical JSON digest and CURRENT transaction unchanged. Thread
// rows are keyed by task and message rows by the thread within that task.
// Punctuation is stored separately so inserting the first key rewrites no peers.
func encodeTaskHistory[T any](cache *taskHistoryCache, name string, rows map[string]T, previous string) (dynamoDBAIAgentClientSnapshotPart, error) {
	h := sha256.New()
	var parts [][]byte
	add := func(raw []byte) { h.Write(raw); parts = append(parts, raw) }
	add([]byte("{"))
	for i, key := range slices.Sorted(maps.Keys(rows)) {
		if i != 0 {
			add([]byte(","))
		}
		data, err := json.Marshal(map[string]T{key: rows[key]})
		if err != nil {
			return dynamoDBAIAgentClientSnapshotPart{}, err
		}
		add(data[1 : len(data)-1])
	}
	add([]byte("}"))
	part := dynamoDBAIAgentClientSnapshotPart{name: name, hash: hex.EncodeToString(h.Sum(nil))}
	if previous == part.hash {
		return part, nil
	}
	for _, raw := range parts {
		body, err := cache.member(raw)
		if err != nil {
			return part, err
		}
		for len(body) > 0 {
			n := min(len(body), conversationChunkBytes)
			part.chunks = append(part.chunks, body[:n])
			body = body[n:]
		}
	}
	// Keep very large manifests readable by deployed replicas.
	if len(part.chunks)*70 > snapshotItemBudget-4096 {
		return encodeChangedSnapshotPart(name, rows, previous)
	}
	return part, nil
}

package riidoaiserver

import (
	"encoding/json"
	"errors"
)

const (
	snapshotItemBudget     = 380 << 10
	conversationChunkPK    = "AI_AGENT_CLIENT#history-chunks"
	conversationChunkBytes = 192 << 10
)

var errSnapshotItemBudget = errors.New("snapshot part exceeds DynamoDB item budget")

// Parts remain one atomic manifest update. Large immutable payloads are staged
// separately, so neither the item nor transaction size grows with the history.
func conversationPartItems(snapshot AIAgentClientSnapshot, part dynamoDBAIAgentClientSnapshotPart) ([]map[string]map[string]string, error) {
	item := dynamoDBAIAgentClientSnapshotPartItem(snapshot, part)
	history := part.name == dynamoDBAIAgentClientSnapshotPartTaskThreadMessages || part.name == dynamoDBAIAgentClientSnapshotPartTaskThreads
	splitHistory := history && snapshotHasConversationHistory(snapshot) && len(part.gzip) > conversationChunkBytes
	if !splitHistory && len(part.chunks) == 0 {
		encoded, err := json.Marshal(item)
		if err != nil {
			return nil, err
		}
		// Keep the rolling replay window inline while it fits. It can grow
		// past the budget even in snapshots without task threads.
		if len(encoded) <= snapshotItemBudget {
			return []map[string]map[string]string{item}, nil
		}
		if part.name != dynamoDBAIAgentClientSnapshotPartEvents {
			return nil, errSnapshotItemBudget
		}
	}
	if len(part.chunks) > 0 {
		item["task_members"] = map[string]string{"S": "v1"}
	}
	items := []map[string]map[string]string{}
	hashes := []string{}
	for offset := 0; offset < len(part.gzip); offset += conversationChunkBytes {
		body := part.gzip[offset:min(offset+conversationChunkBytes, len(part.gzip))]
		part.chunks = append(part.chunks, body)
	}
	for _, body := range part.chunks {
		hash := sha256Hex([]byte(body))
		hashes = append(hashes, hash)
		items = append(items, historyBodyItem(hash, body))
	}
	manifest, err := json.Marshal(hashes)
	if err != nil {
		return nil, err
	}
	delete(item, "part_gzip")
	item["chunk_hashes_json"] = map[string]string{"S": string(manifest)}
	encoded, err := json.Marshal(item)
	if err != nil {
		return nil, err
	}
	if len(encoded) > snapshotItemBudget {
		return nil, errSnapshotItemBudget
	}
	return append(items, item), nil
}

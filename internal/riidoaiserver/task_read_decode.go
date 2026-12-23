package riidoaiserver

import (
	"encoding/json"
)

func (r *taskReadRequest) decode(name, expected string, item map[string]map[string]string, items []map[string]map[string]string, snapshot *AIAgentClientSnapshot) error {
	if expected == "" || expected != dynamoDBStringValue(item, "part_hash") {
		return errAIAgentSnapshotConflict
	}
	if cached := r.hits[name]; cached != nil && cached.hash == expected &&
		cached.chunks == dynamoDBStringValue(item, "chunk_hashes_json") && cached.inline == dynamoDBStringValue(item, "part_gzip") {
		return r.selectRows(name, cached, snapshot)
	}
	// Subscribers can all miss the same new manifest before the first decode
	// finishes. Coordinate only CPU work per immutable part, never network reads.
	gate := &r.index.threadDecode
	if name == dynamoDBAIAgentClientSnapshotPartTaskThreadMessages {
		gate = &r.index.messageDecode
	}
	gate.Lock()
	defer gate.Unlock()
	if r.hit(item) {
		return r.selectRows(name, r.hits[name], snapshot)
	}
	raw, err := snapshotPartRaw(item, items)
	if err != nil {
		return err
	}
	if sha256Hex(raw) != expected {
		return errAIAgentSnapshotConflict
	}
	entry := &taskPartIndex{hash: expected, chunks: dynamoDBStringValue(item, "chunk_hashes_json"), inline: dynamoDBStringValue(item, "part_gzip")}
	if r.full {
		var decoded AIAgentClientSnapshot
		if err = unmarshalDynamoDBAIAgentClientSnapshotPart(name, raw, &decoded); err != nil {
			return err
		}
		entry.threads, entry.messages = decoded.TaskThreads, decoded.TaskThreadMessages
	} else if err = json.Unmarshal(raw, &entry.rows); err != nil {
		return err
	}
	if err = r.selectRows(name, entry, snapshot); err != nil {
		return err
	}
	r.slot(name).Store(entry)
	return nil
}

func (r *taskReadRequest) selectRows(name string, entry *taskPartIndex, s *AIAgentClientSnapshot) error {
	if r.full {
		if name == dynamoDBAIAgentClientSnapshotPartTaskThreads {
			s.TaskThreads = entry.threads
		} else {
			s.TaskThreadMessages = entry.messages
		}
		return nil
	}
	if name == dynamoDBAIAgentClientSnapshotPartTaskThreads {
		if raw := entry.rows[r.task]; raw != nil {
			var rows []AIAgentTaskThreadRecord
			if err := json.Unmarshal(raw, &rows); err != nil {
				return err
			}
			s.TaskThreads = map[string][]AIAgentTaskThreadRecord{r.task: rows}
		}
		return nil
	}
	s.TaskThreadMessages = map[string][]AIAgentTaskThreadHistoryMessage{}
	for _, thread := range s.TaskThreads[r.task] {
		if raw := entry.rows[thread.ThreadID]; raw != nil {
			var rows []AIAgentTaskThreadHistoryMessage
			if err := json.Unmarshal(raw, &rows); err != nil {
				return err
			}
			s.TaskThreadMessages[thread.ThreadID] = rows
		}
	}
	return nil
}

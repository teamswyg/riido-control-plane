package riidoaiserver

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
)

// Exactly one verified generation per part. Never cache permissions, principals,
// mutable store rows, or the CURRENT item. Inline payloads and ordered chunk
// manifests must match the previously verified bytes even on a hash hit.
type taskReadIndex struct {
	threads, messages           atomic.Pointer[taskPartIndex]
	threadDecode, messageDecode sync.Mutex
}
type taskPartIndex struct {
	hash, chunks, inline string
	rows                 map[string]json.RawMessage
	threads              map[string][]AIAgentTaskThreadRecord
	messages             map[string][]AIAgentTaskThreadHistoryMessage
}
type (
	taskReadKey     struct{}
	taskReadRequest struct {
		task  string
		full  bool
		index *taskReadIndex
		hits  map[string]*taskPartIndex
	}
)

// A fresh hit set per transaction. Only restore (which deep copies the
// verified rows) and the read-only side of the onboarding merge may use it.
// Always re-read CURRENT, membership, authorization and generation fences.
func (s *DynamoDBAIAgentClientSnapshot) writerHistory() *taskReadRequest {
	return &taskReadRequest{full: true, index: &s.projectionIndex, hits: make(map[string]*taskPartIndex)}
}

func withTaskRead(ctx context.Context, task string) context.Context {
	if task == "" {
		return ctx
	}
	return context.WithValue(ctx, taskReadKey{}, task)
}

func (r *taskReadRequest) slot(name string) *atomic.Pointer[taskPartIndex] {
	switch name {
	case dynamoDBAIAgentClientSnapshotPartTaskThreads:
		return &r.index.threads
	case dynamoDBAIAgentClientSnapshotPartTaskThreadMessages:
		return &r.index.messages
	}
	return nil
}

func (r *taskReadRequest) hit(item map[string]map[string]string) bool {
	name := dynamoDBAIAgentClientSnapshotPartName(item)
	slot := r.slot(name)
	if slot == nil {
		return false
	}
	entry := slot.Load()
	if entry == nil || entry.hash != dynamoDBStringValue(item, "part_hash") || entry.chunks != dynamoDBStringValue(item, "chunk_hashes_json") || entry.inline != dynamoDBStringValue(item, "part_gzip") {
		return false
	}
	r.hits[name] = entry
	return true
}

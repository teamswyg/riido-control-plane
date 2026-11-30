package riidoaiserver

import (
	"encoding/json"
	"fmt"
)

func encodeDynamoDBAIAgentClientSnapshotPart(name string, value any) (dynamoDBAIAgentClientSnapshotPart, error) {
	return encodeDynamoDBAIAgentClientSnapshotPartCached(name, value, nil)
}

func encodeDynamoDBAIAgentClientSnapshotPartCached(name string, value any, cache *snapshotPartCompressionCache) (dynamoDBAIAgentClientSnapshotPart, error) {
	jsonBytes, err := json.Marshal(value)
	if err != nil {
		return dynamoDBAIAgentClientSnapshotPart{}, fmt.Errorf("encode AI Agent client snapshot part %s: %w", name, err)
	}
	hash := sha256Hex(jsonBytes)
	if cached, ok := cache.lookup(name, hash); ok {
		return cached, nil
	}
	gzipped, err := gzipBase64(jsonBytes)
	if err != nil {
		return dynamoDBAIAgentClientSnapshotPart{}, fmt.Errorf("gzip AI Agent client snapshot part %s: %w", name, err)
	}
	part := dynamoDBAIAgentClientSnapshotPart{
		name: name,
		gzip: gzipped,
		hash: hash,
	}
	cache.remember(part)
	return part, nil
}

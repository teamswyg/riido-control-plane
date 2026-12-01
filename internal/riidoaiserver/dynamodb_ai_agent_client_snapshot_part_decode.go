package riidoaiserver

import "fmt"

// Use the same bytes that passed the committed part hash and chunk checks.
func decodeVerifiedSnapshotPart(name string, item map[string]map[string]string, snapshot *AIAgentClientSnapshot, items []map[string]map[string]string, verifiedChunks map[string][]byte) error {
	if raw, ok := verifiedChunks[name]; ok {
		delete(verifiedChunks, name)
		return unmarshalDynamoDBAIAgentClientSnapshotPart(name, raw, snapshot)
	}
	return decodeDynamoDBAIAgentClientSnapshotPart(name, item, snapshot, items)
}

func decodeDynamoDBAIAgentClientSnapshotPart(name string, item map[string]map[string]string, snapshot *AIAgentClientSnapshot, related ...[]map[string]map[string]string) error {
	var items []map[string]map[string]string
	if len(related) > 0 {
		items = related[0]
	}
	raw, err := snapshotPartRaw(item, items)
	if err != nil {
		return fmt.Errorf("decode DynamoDB AI Agent client snapshot part %s gzip: %w", name, err)
	}
	return unmarshalDynamoDBAIAgentClientSnapshotPart(name, raw, snapshot)
}

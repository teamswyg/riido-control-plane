package riidoaiserver

func (s *DynamoDBAIAgentClientSnapshot) encodeSnapshot(snapshot AIAgentClientSnapshot, previousHashes map[string]string) ([]map[string]map[string]string, map[string]string, int64, error) {
	return encodeSplitDynamoDBAIAgentClientSnapshotCached(snapshot, previousHashes, &s.compressionCache)
}

func encodeSplitDynamoDBAIAgentClientSnapshot(snapshot AIAgentClientSnapshot, previousHashes map[string]string) ([]map[string]map[string]string, map[string]string, int64, error) {
	return encodeSplitDynamoDBAIAgentClientSnapshotCached(snapshot, previousHashes, nil)
}

func encodeSplitDynamoDBAIAgentClientSnapshotCached(snapshot AIAgentClientSnapshot, previousHashes map[string]string, cache *snapshotPartCompressionCache) ([]map[string]map[string]string, map[string]string, int64, error) {
	parts, err := encodeDynamoDBAIAgentClientSnapshotParts(snapshot, cache)
	if err != nil {
		return nil, nil, 0, err
	}
	items := make([]map[string]map[string]string, 0, len(parts)+1)
	hashes := make(map[string]string, len(parts))
	var encodedBytes int64
	for _, part := range parts {
		hashes[part.name] = part.hash
		encodedBytes += int64(len(part.gzip))
		// Always couple membership to CURRENT, including unchanged membership.
		// A different writer may have replaced the physical part since our load.
		if part.name != dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships && previousHashes != nil && previousHashes[part.name] == part.hash {
			continue
		}
		partItems, err := conversationPartItems(snapshot, part)
		if err != nil {
			return nil, nil, 0, err
		}
		items = append(items, partItems...)
	}
	items = append(items, dynamoDBAIAgentClientSnapshotManifestItem(snapshot, hashes))
	return items, hashes, encodedBytes, nil
}

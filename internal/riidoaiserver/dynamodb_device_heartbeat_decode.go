package riidoaiserver

func decodeDeviceHeartbeatSnapshot(current map[string]map[string]string, items []map[string]map[string]string) (AIAgentClientSnapshot, error) {
	return (*runtimePartIndex)(nil).decodeDeviceParts(current, items, deviceHeartbeatSnapshotParts)
}

func (idx *runtimePartIndex) decodeDeviceParts(current map[string]map[string]string, items []map[string]map[string]string, selected []string) (AIAgentClientSnapshot, error) {
	if dynamoDBStringValue(current, "pk") != dynamoDBAIAgentClientSnapshotPK ||
		dynamoDBStringValue(current, "schema_version") != AIAgentClientPersistenceSchemaVersion ||
		dynamoDBStringValue(current, "storage_version") != dynamoDBAIAgentClientSnapshotSplitStorageVersion {
		return AIAgentClientSnapshot{}, errAIAgentSnapshotConflict
	}
	hashes := map[string]string{}
	if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
		return AIAgentClientSnapshot{}, err
	}
	snapshot := dynamoDBAIAgentClientSnapshotFromManifest(current)
	parts := dynamoDBAIAgentClientSnapshotItemsByPart(items)
	for _, name := range selected {
		// Connections were optional on earlier commits. Ignore an uncommitted
		// leftover, but reject missing or invalid data advertised by CURRENT.
		if _, advertised := hashes[name]; !advertised && name == dynamoDBAIAgentClientSnapshotPartDeviceConnections {
			continue
		}
		item := parts[name]
		if dynamoDBStringValue(item, "pk") != dynamoDBAIAgentClientSnapshotPK ||
			dynamoDBStringValue(item, "sk") != dynamoDBAIAgentClientSnapshotPartSK(name) ||
			dynamoDBStringValue(item, "part_name") != name ||
			dynamoDBStringValue(item, "schema_version") != snapshot.SchemaVersion ||
			dynamoDBStringValue(item, "storage_version") != dynamoDBAIAgentClientSnapshotSplitStorageVersion ||
			dynamoDBStringValue(item, "chunk_hashes_json") != "" {
			return AIAgentClientSnapshot{}, errAIAgentSnapshotConflict
		}
		if used, err := idx.read(name, hashes[name], item, &snapshot); used {
			if err != nil {
				return AIAgentClientSnapshot{}, err
			}
			continue
		}
		raw, err := snapshotPartRaw(item, nil)
		if err != nil || hashes[name] == "" || sha256Hex(raw) != hashes[name] || hashes[name] != dynamoDBStringValue(item, "part_hash") {
			return AIAgentClientSnapshot{}, errAIAgentSnapshotConflict
		}
		if err := unmarshalDynamoDBAIAgentClientSnapshotPart(name, raw, &snapshot); err != nil {
			return AIAgentClientSnapshot{}, err
		}
	}
	return snapshot, nil
}

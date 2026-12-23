package riidoaiserver

import (
	"errors"
	"fmt"
)

func decodeSplitDynamoDBAIAgentClientSnapshot(items []map[string]map[string]string) (AIAgentClientSnapshot, int64, error) {
	return decodeSnapshotWithHistory(items, nil)
}

func decodeSnapshotWithHistory(items []map[string]map[string]string, history *taskReadRequest) (AIAgentClientSnapshot, int64, error) {
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if current == nil {
		return AIAgentClientSnapshot{}, 0, errors.New("decode DynamoDB AI Agent client split snapshot: CURRENT item is required")
	}
	if dynamoDBStringValue(current, "storage_version") != dynamoDBAIAgentClientSnapshotSplitStorageVersion {
		return AIAgentClientSnapshot{}, 0, fmt.Errorf("unsupported AI Agent client snapshot storage_version %q", dynamoDBStringValue(current, "storage_version"))
	}
	// A consistent Query is not a multi-item snapshot. Reject mixed parts
	// observed across a concurrent atomic write before publishing any state.
	hashes := map[string]string{}
	if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
		return AIAgentClientSnapshot{}, 0, err
	}
	parts := dynamoDBAIAgentClientSnapshotItemsByPart(items)
	snapshot := dynamoDBAIAgentClientSnapshotFromManifest(current)
	verifiedParts := make(map[string][]byte, 3)
	for name, hash := range hashes {
		item := parts[name]
		if history != nil && history.full && history.slot(name) != nil {
			if err := history.decode(name, hash, item, items, &snapshot); err != nil {
				return AIAgentClientSnapshot{}, 0, err
			}
			continue
		}
		raw, err := snapshotPartRaw(item, items)
		if err != nil || hash != sha256Hex(raw) {
			return AIAgentClientSnapshot{}, 0, errAIAgentSnapshotConflict
		}
		if name != dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships {
			verifiedParts[name] = raw
		}
	}
	var encodedBytes int64
	for _, name := range dynamoDBAIAgentClientSnapshotRequiredPartNames {
		item := parts[name]
		if item == nil {
			return AIAgentClientSnapshot{}, 0, fmt.Errorf("decode DynamoDB AI Agent client split snapshot: part %s is required", name)
		}
		encodedBytes += int64(len(dynamoDBStringValue(item, "part_gzip")))
		if history != nil && history.full && history.slot(name) != nil && hashes[name] != "" {
			continue
		}
		if err := decodeVerifiedSnapshotPart(name, item, &snapshot, items, verifiedParts); err != nil {
			return AIAgentClientSnapshot{}, 0, err
		}
	}
	for _, name := range dynamoDBAIAgentClientSnapshotOptionalPartNames {
		if name == dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships {
			if err := decodeCommittedTaskAgentMemberships(current, parts[name], &snapshot); err != nil {
				return AIAgentClientSnapshot{}, 0, err
			}
			if snapshot.TaskAgentMemberships != nil {
				encodedBytes += int64(len(dynamoDBStringValue(parts[name], "part_gzip")))
			}
			continue
		}
		item := parts[name]
		if item == nil {
			continue
		}
		encodedBytes += int64(len(dynamoDBStringValue(item, "part_gzip")))
		if history != nil && history.full && history.slot(name) != nil && hashes[name] != "" {
			continue
		}
		if err := decodeVerifiedSnapshotPart(name, item, &snapshot, items, verifiedParts); err != nil {
			return AIAgentClientSnapshot{}, 0, err
		}
	}
	if snapshot.SchemaVersion != AIAgentClientPersistenceSchemaVersion {
		return AIAgentClientSnapshot{}, 0, fmt.Errorf("unsupported AI Agent client snapshot schema_version %q", snapshot.SchemaVersion)
	}
	return snapshot, encodedBytes, nil
}

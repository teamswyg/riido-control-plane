package riidoaiserver

import (
	"context"
	"fmt"
	"slices"
)

func decodeAgentReadProjection(ctx context.Context, items []map[string]map[string]string, selected []string, cache *rosterThreadCache) (AIAgentClientSnapshot, int64, error) {
	return (*runtimePartIndex)(nil).decodeAgentReadProjection(ctx, items, selected, cache)
}

func (idx *runtimePartIndex) decodeAgentReadProjection(ctx context.Context, items []map[string]map[string]string, selected []string, cache *rosterThreadCache) (AIAgentClientSnapshot, int64, error) {
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if dynamoDBStringValue(current, "storage_version") != dynamoDBAIAgentClientSnapshotSplitStorageVersion {
		return AIAgentClientSnapshot{}, 0, fmt.Errorf("unsupported snapshot read storage version")
	}
	snapshot := dynamoDBAIAgentClientSnapshotFromManifest(current)
	if snapshot.SchemaVersion != AIAgentClientPersistenceSchemaVersion {
		return snapshot, 0, fmt.Errorf("unsupported snapshot read schema version")
	}
	hashes := map[string]string{}
	if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
		return snapshot, 0, err
	}
	parts := dynamoDBAIAgentClientSnapshotItemsByPart(items)
	var bytes int64
	for _, name := range selected {
		item := parts[name]
		if name == dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships {
			if err := decodeCommittedTaskAgentMemberships(current, item, &snapshot); err != nil {
				return snapshot, bytes, err
			}
			continue
		}
		required := slices.Contains(dynamoDBAIAgentClientSnapshotRequiredPartNames, name)
		expected, advertised := hashes[name]
		if item == nil {
			if required || advertised {
				return snapshot, bytes, errAIAgentSnapshotConflict
			}
			continue
		}
		// Optional leftovers not in CURRENT have no committed owner.
		if !required && !advertised {
			continue
		}
		if read, _ := ctx.Value(taskReadKey{}).(*taskReadRequest); read != nil && advertised && read.slot(name) != nil {
			if err := read.decode(name, expected, item, items, &snapshot); err != nil {
				return snapshot, bytes, err
			}
			bytes += int64(len(dynamoDBStringValue(item, "part_gzip")))
			continue
		}
		if used, err := idx.read(name, expected, item, &snapshot); used {
			if err != nil {
				return snapshot, bytes, err
			}
			bytes += int64(len(dynamoDBStringValue(item, "part_gzip")))
			continue
		}
		raw, err := snapshotPartRaw(item, items)
		if err != nil {
			return snapshot, bytes, err
		}
		if advertised && (expected == "" || expected != sha256Hex(raw) || dynamoDBStringValue(item, "part_hash") != expected) {
			return snapshot, bytes, errAIAgentSnapshotConflict
		}
		if cache != nil && advertised && name == dynamoDBAIAgentClientSnapshotPartTaskThreads {
			snapshot.TaskThreads, err = cache.read(ctx, expected, raw)
		} else {
			err = unmarshalDynamoDBAIAgentClientSnapshotPart(name, raw, &snapshot)
		}
		if err != nil {
			return snapshot, bytes, err
		}
		bytes += int64(len(dynamoDBStringValue(item, "part_gzip")))
	}
	if read, _ := ctx.Value(streamReadKey{}).(*streamRead); read != nil {
		read.observe(snapshot.WorkspaceID, hashes)
	}
	return snapshot, bytes, nil
}

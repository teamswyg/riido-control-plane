package riidoaiserver

import "fmt"

func decodeWorkspaceProfilesSnapshot(current map[string]map[string]string, items []map[string]map[string]string) (workspaceProfilesSnapshot, error) {
	if dynamoDBStringValue(current, "storage_version") != dynamoDBAIAgentClientSnapshotSplitStorageVersion {
		return workspaceProfilesSnapshot{}, fmt.Errorf("unsupported workspace profiles storage version")
	}
	hashes := map[string]string{}
	if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
		return workspaceProfilesSnapshot{}, err
	}
	parts := dynamoDBAIAgentClientSnapshotItemsByPart(items)
	verified := map[string][]byte{}
	for _, name := range workspaceProfilesPartNames {
		expected, advertised := hashes[name]
		if name == dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships && !advertised {
			continue
		}
		item := parts[name]
		raw, err := snapshotPartRaw(item, items)
		if advertised && (err != nil || sha256Hex(raw) != expected) {
			return workspaceProfilesSnapshot{}, errAIAgentSnapshotConflict
		}
		if item == nil {
			return workspaceProfilesSnapshot{}, fmt.Errorf("workspace profiles snapshot part %s is required", name)
		}
		if err != nil {
			return workspaceProfilesSnapshot{}, fmt.Errorf("decode workspace profiles part %s: %w", name, err)
		}
		verified[name] = raw
	}
	snapshot := dynamoDBAIAgentClientSnapshotFromManifest(current)
	for _, name := range workspaceProfilesPartNames[:2] {
		if err := unmarshalDynamoDBAIAgentClientSnapshotPart(name, verified[name], &snapshot); err != nil {
			return workspaceProfilesSnapshot{}, err
		}
	}
	if err := decodeCommittedTaskAgentMemberships(current, parts[dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships], &snapshot); err != nil {
		return workspaceProfilesSnapshot{}, err
	}
	if snapshot.SchemaVersion != AIAgentClientPersistenceSchemaVersion {
		return workspaceProfilesSnapshot{}, fmt.Errorf("unsupported workspace profiles snapshot schema version")
	}
	return workspaceProfilesSnapshot{
		SchemaVersion: snapshot.SchemaVersion, WorkspaceID: snapshot.WorkspaceID,
		Agents: snapshot.Agents, TaskThreads: snapshot.TaskThreads, TaskAgentMemberships: snapshot.TaskAgentMemberships,
	}, nil
}

package riidoaiserver

// withoutUncommittedCommentThreadLinks drops a pending-link item the committed
// manifest does not list. A replica that predates the part rewrites CURRENT
// without it and leaves the item behind; loading that orphan would restore old
// links and make every scoped save see a part hash the manifest never had.
func withoutUncommittedCommentThreadLinks(items []map[string]map[string]string) ([]map[string]map[string]string, error) {
	manifest := dynamoDBStringValue(dynamoDBAIAgentClientSnapshotCurrentItem(items), "part_hashes_json")
	if manifest == "" {
		return items, nil
	}
	var committed map[string]string
	if err := decodeConversationManifestHashes([]byte(manifest), &committed); err != nil {
		return nil, err
	}
	if _, listed := committed[dynamoDBAIAgentClientSnapshotPartCommentThreadLinks]; listed {
		return items, nil
	}
	kept := make([]map[string]map[string]string, 0, len(items))
	for _, item := range items {
		if dynamoDBAIAgentClientSnapshotPartName(item) != dynamoDBAIAgentClientSnapshotPartCommentThreadLinks {
			kept = append(kept, item)
		}
	}
	return kept, nil
}

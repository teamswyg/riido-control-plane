package riidoaiserver

import "context"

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

// withCommentThreadLinksPart writes the links part only while links exist, so a
// snapshot without early links stays identical to what older replicas write.
func withCommentThreadLinksPart(values []struct {
	name  string
	value any
}, links map[string]pendingCommentThreadLink,
) []struct {
	name  string
	value any
} {
	if len(links) == 0 {
		return values
	}
	return append(values, struct {
		name  string
		value any
	}{dynamoDBAIAgentClientSnapshotPartCommentThreadLinks, links})
}

type commentThreadLinkMutationContextKey struct{}

// requiresWholeSnapshotBaseline marks writers that save their whole cached
// snapshot for one small change: they commit only when every committed part
// still matches their load, so they never restore another replica's state.
func requiresWholeSnapshotBaseline(ctx context.Context) bool {
	onboarding, _ := ctx.Value(onboardingAgentCreateMutationContextKey{}).(bool)
	link, _ := ctx.Value(commentThreadLinkMutationContextKey{}).(bool)
	return onboarding || link
}

// deleteClearedCommentThreadLinks removes the links item in the transaction
// that drops its manifest entry, so no binary can load an orphaned copy.
func (s *DynamoDBAIAgentClientSnapshot) deleteClearedCommentThreadLinks(committedHashes, written map[string]string) []dynamoDBTransactWriteItem {
	part := dynamoDBAIAgentClientSnapshotPartCommentThreadLinks
	if _, kept := written[part]; kept || committedHashes[part] == "" {
		return nil
	}
	// The same transaction is conditioned on the committed manifest, so a
	// concurrent links change fails it before this delete can apply.
	return []dynamoDBTransactWriteItem{{Delete: &dynamoDBTransactWriteDeleteAction{
		TableName: s.tableName,
		Key:       map[string]map[string]string{"pk": {"S": dynamoDBAIAgentClientSnapshotPK}, "sk": {"S": dynamoDBAIAgentClientSnapshotPartSK(part)}},
	}}}
}

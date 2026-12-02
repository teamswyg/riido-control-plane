package riidoaiserver

import (
	"context"
	"slices"
)

// Fresh reads already atomically load every known part. Extra manifest parts
// retain the existing Query fallback, including its final consistency fence.
func (s *DynamoDBAIAgentClientSnapshot) loadSnapshotItems(ctx context.Context, credentials AWSCredentials) ([]map[string]map[string]string, bool, error) {
	fresh, _ := ctx.Value(taskAgentFreshSnapshotContextKey{}).(bool)
	if !fresh {
		items, err := s.querySnapshotItems(ctx, credentials)
		return items, false, err
	}
	items, err := s.readMembershipCommit(ctx, nil, credentials)
	if err != nil {
		return nil, false, err
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if len(current) == 0 || dynamoDBAIAgentClientSnapshotItemIsLegacy(current) {
		return items, true, nil
	}
	extra, err := snapshotHasAdditionalManifestParts(current)
	if err != nil {
		return nil, false, err
	}
	if !extra {
		return items, true, nil
	}
	items, err = s.querySnapshotItems(ctx, credentials)
	return items, false, err
}

func snapshotHasAdditionalManifestParts(current map[string]map[string]string) (bool, error) {
	hashes := map[string]string{}
	if err := decodeConversationManifestHashes([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
		return false, err
	}
	for name := range hashes {
		if !slices.Contains(dynamoDBAIAgentClientSnapshotPartNames, name) {
			return true, nil
		}
	}
	return false, nil
}

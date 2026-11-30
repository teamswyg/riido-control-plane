package riidoaiserver

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

func (s *DynamoDBAIAgentClientSnapshot) load(ctx context.Context, credentials AWSCredentials) (snapshot AIAgentClientSnapshot, ok bool, err error) {
	startedAt := time.Now()
	var snapshotBytes int64
	defer func() {
		s.observeAIAgentClientSnapshot(AIAgentClientSnapshotLoad, startedAt, snapshotBytes, err)
	}()
	var items []map[string]map[string]string
	isFresh, _ := ctx.Value(taskAgentFreshSnapshotContextKey{}).(bool)
	if isFresh {
		// Fresh membership reads atomically replace CURRENT and every split part.
		// Querying those same parts first adds no authoritative input.
		items, err = s.readMembershipCommit(ctx, nil, credentials)
	} else {
		items, err = s.querySnapshotItems(ctx, credentials)
	}
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if len(current) == 0 {
		return AIAgentClientSnapshot{}, false, nil
	}
	if dynamoDBAIAgentClientSnapshotItemIsLegacy(current) {
		return s.loadLegacySnapshot(ctx, current, credentials)
	}
	if isFresh {
		needsQuery, checkErr := snapshotHasAdditionalManifestParts(current)
		if checkErr != nil {
			return AIAgentClientSnapshot{}, false, checkErr
		}
		if needsQuery {
			// Keep the existing reader's support for additional manifest parts.
			items, err = s.querySnapshotItems(ctx, credentials)
			if err != nil {
				return AIAgentClientSnapshot{}, false, err
			}
			isFresh = false
		}
	}
	if !isFresh {
		items, err = s.readMembershipCommit(ctx, items, credentials)
		if err != nil {
			return AIAgentClientSnapshot{}, false, err
		}
	}
	snapshot, snapshotBytes, err = decodeSplitDynamoDBAIAgentClientSnapshot(items)
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	s.partHashes = dynamoDBAIAgentClientSnapshotPartHashes(items)
	s.onboardingBaseline = onboardingOwnedSnapshot(snapshot)
	return snapshot, true, nil
}

func (s *DynamoDBAIAgentClientSnapshot) loadLegacySnapshot(ctx context.Context, current map[string]map[string]string, credentials AWSCredentials) (AIAgentClientSnapshot, bool, error) {
	snapshot, _, err := decodeLegacyDynamoDBAIAgentClientSnapshot(current)
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	_ = s.save(ctx, snapshot, credentials)
	return snapshot, true, nil
}

func (s *DynamoDBAIAgentClientSnapshot) querySnapshotItems(ctx context.Context, credentials AWSCredentials) ([]map[string]map[string]string, error) {
	body, err := s.doSnapshotQuery(ctx, credentials)
	if err != nil {
		return nil, err
	}
	var response struct {
		Items []map[string]map[string]string `json:"Items"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode DynamoDB AI Agent client snapshot response: %w", err)
	}
	return response.Items, nil
}

func (s *DynamoDBAIAgentClientSnapshot) snapshotLoadTraceAttrs() []TraceAttribute {
	return []TraceAttribute{
		StringTraceAttribute(metadatakeys.RiidoStoreOperation.String(), AIAgentClientSnapshotLoad.String()),
	}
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

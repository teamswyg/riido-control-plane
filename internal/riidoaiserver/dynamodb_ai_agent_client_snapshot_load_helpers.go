package riidoaiserver

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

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

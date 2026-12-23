package riidoaiserver

import (
	"context"
	"encoding/json"
	"time"
)

// This revision is only a wake-up hint. Never serve bindings from it. In
// particular, unrelated conversation writes should not wake every daemon.
func (s *DynamoDBAIAgentClientSnapshot) bindingRevision(ctx context.Context) string {
	credentials, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return ""
	}
	payload, err := json.Marshal(map[string]any{
		"TableName": s.tableName, "ConsistentRead": true,
		"Key":                  map[string]map[string]string{"pk": {"S": dynamoDBAIAgentClientSnapshotPK}, "sk": {"S": dynamoDBAIAgentClientSnapshotSK}},
		"ProjectionExpression": "part_hashes_json",
	})
	if err != nil {
		return ""
	}
	body, err := doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBGetItemTarget, payload: payload, credentials: credentials, httpClient: s.httpClient, now: s.now})
	if err != nil {
		return ""
	}
	var result struct{ Item map[string]map[string]string }
	hashes := map[string]string{}
	if json.Unmarshal(body, &result) != nil || decodeConversationManifestHashes([]byte(dynamoDBStringValue(result.Item, "part_hashes_json")), &hashes) != nil {
		return ""
	}
	var revision string
	for _, part := range agentReadParts(agentReadRuntime) {
		if hashes[part] == "" && part != dynamoDBAIAgentClientSnapshotPartDeviceConnections {
			return ""
		}
		revision += ":" + hashes[part]
	}
	return revision
}

func (s Server) streamHub(signals AssignmentNotificationStore) *assignmentChangeHub {
	store, ok := signals.(*Store)
	if !ok {
		return nil
	}
	native, ok := store.operationStore.(*DynamoDBAssignmentOperationStore)
	devices := s.presenceStore()
	if !ok || native == nil || devices == nil {
		return nil
	}
	hub := store.assignmentChanges
	hub.start.Do(func() { go hub.follow(store.done, native, devices) })
	return hub
}

func (h *assignmentChangeHub) bindingVersion() string {
	if h == nil {
		return ""
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if time.Since(h.checkedAt) > 4*time.Second {
		return ""
	}
	return h.revision
}

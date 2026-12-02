package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
)

func externalSessionDynamoKey(kind, digest string) map[string]map[string]string {
	return map[string]map[string]string{"pk": {"S": "CLI_EXTERNAL_SESSION#" + digest}, "sk": {"S": kind}}
}

// Provider IDs can identify the same retained session across Agent profiles.
// Never expose the raw provider session identifier in keys or error responses.
func externalSessionOwnerKey(provider, nativeID string) map[string]map[string]string {
	return externalSessionDynamoKey("OWNER", externalSessionDigest(provider, nativeID))
}

func (s *DynamoDBAssignmentOperationStore) externalSessionOwner(ctx context.Context, key map[string]map[string]string, credentials AWSCredentials) (externalSessionOwner, error) {
	item, exists, err := s.getTaskAgentItem(ctx, key, credentials)
	if err != nil || !exists {
		return externalSessionOwner{}, err
	}
	var owner externalSessionOwner
	if json.Unmarshal([]byte(dynamoDBStringValue(item, "payload")), &owner) != nil || owner.Revision == "" || owner.Revision != dynamoDBStringValue(item, "revision") || !owner.valid() {
		return externalSessionOwner{}, errors.New("invalid native session ownership record")
	}
	return owner, nil
}

func (o externalSessionOwner) valid() bool {
	if o.NativeAssignmentID != "" {
		return o.Binding == "" && o.Lease.State == ""
	}
	return o.Binding != "" && o.Lease.LeaseID != "" && !o.Lease.ExpiresAt.IsZero() && (o.Lease.State == "active" || o.Lease.State == "released")
}

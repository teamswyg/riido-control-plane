package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
)

type externalSessionReceipt struct {
	Digest string               `json:"digest"`
	Lease  externalSessionLease `json:"lease"`
}

func (s *DynamoDBAssignmentOperationStore) readExternalSessionReceipt(ctx context.Context, key map[string]map[string]string, digest string, credentials AWSCredentials) (externalSessionLease, bool, error) {
	item, found, err := s.getTaskAgentItem(ctx, key, credentials)
	if err != nil || !found {
		return externalSessionLease{}, false, err
	}
	var receipt externalSessionReceipt
	if err := json.Unmarshal([]byte(dynamoDBStringValue(item, "payload")), &receipt); err != nil || receipt.Digest == "" || receipt.Lease.LeaseID == "" {
		return externalSessionLease{}, false, errors.New("invalid external session receipt")
	}
	if receipt.Digest != digest {
		return externalSessionLease{}, false, errExternalSessionRequestConflict
	}
	return receipt.Lease, true, nil
}

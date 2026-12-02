package riidoaiserver

import (
	"context"
	"encoding/json"
	"maps"
	"strconv"
	"time"
)

func (s *DynamoDBAssignmentOperationStore) commitExternalLease(ctx context.Context, credentials AWSCredentials, items []dynamoDBTransactWriteItem, receiptKey sessionDynamoItem, digest string, next externalSessionOwner, now time.Time) (externalSessionLease, error) {
	receipt, err := json.Marshal(externalSessionReceipt{Digest: digest, Lease: next.Lease})
	if err != nil {
		return externalSessionLease{}, err
	}
	receiptItem := maps.Clone(receiptKey)
	receiptItem["payload"] = map[string]string{"S": string(receipt)}
	receiptItem[assignmentContextTTLAttribute] = map[string]string{"N": strconv.FormatInt(now.Add(7*24*time.Hour).Unix(), 10)}
	items = append(items, dynamoDBTransactWriteItem{Put: &dynamoDBTransactWritePutAction{TableName: s.tableName, Item: receiptItem, ConditionExpression: "attribute_not_exists(pk)"}})
	payload, err := json.Marshal(struct{ TransactItems []dynamoDBTransactWriteItem }{items})
	if err != nil {
		return externalSessionLease{}, err
	}
	_, err = doDynamoDBJSON(ctx, dynamoDBRequest{endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region, target: dynamoDBTransactWriteTarget, payload: payload, credentials: credentials, httpClient: s.httpClient, now: s.now})
	if err == nil {
		return next.Lease, nil
	}
	// A lost response may follow a committed transaction. Recover only the
	// original actor's exact request, without reviving or extending its lease.
	result, found, readErr := s.readExternalSessionReceipt(ctx, receiptKey, digest, credentials)
	if found || readErr != nil {
		return result, readErr
	}
	if isDynamoDBTransactionContention(err) {
		return externalSessionLease{}, errExternalSessionBusy
	}
	return externalSessionLease{}, err
}

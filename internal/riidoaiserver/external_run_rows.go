package riidoaiserver

import (
	"context"
	"encoding/json"
)

type runRows struct {
	store   *DynamoDBAssignmentOperationStore
	creds   AWSCredentials
	binding string
	thread  AIAgentTaskThreadHistoryRecord
}

func (rows runRows) recordKey(steps bool) sessionDynamoItem {
	if steps {
		return externalSessionDynamoKey("RUN_STEPS", externalSessionDigest(rows.binding, rows.thread.RunID))
	}
	return externalSessionDynamoKey("RUN_RECORD", rows.binding)
}

func (rows runRows) read(ctx context.Context, steps bool) (runRecord, error) {
	var r runRecord
	item, found, err := rows.store.getTaskAgentItem(ctx, rows.recordKey(steps), rows.creds)
	if err != nil || !found {
		return r, err
	}
	if json.Unmarshal([]byte(dynamoDBStringValue(item, "payload")), &r) != nil || r.Revision == "" || r.Revision != dynamoDBStringValue(item, "revision") {
		return runRecord{}, errSessionAuthorityUnavailable
	}
	return r, nil
}

func (rows runRows) view(ctx context.Context) (runView, error) {
	brief, err := rows.read(ctx, false)
	if err != nil {
		return runView{}, err
	}
	steps, err := rows.read(ctx, true)
	if err != nil {
		return runView{}, err
	}
	brief.Steps = steps.Steps
	return brief.view(rows.thread), nil
}

func (rows runRows) replay(ctx context.Context, q runRequest) (runView, bool, error) {
	key := rows.receiptKey(q)
	item, found, err := rows.store.getTaskAgentItem(ctx, key, rows.creds)
	if err != nil || !found {
		return runView{}, false, err
	}
	var receipt runReceipt
	if json.Unmarshal([]byte(dynamoDBStringValue(item, "payload")), &receipt) != nil || receipt.ObjectID == "" || receipt.Digest != q.digest() {
		return runView{}, false, errExternalSessionRequestConflict
	}
	view, err := rows.view(ctx)
	view.ObjectID = receipt.ObjectID
	return view, true, err
}

func (rows runRows) receiptKey(q runRequest) sessionDynamoItem {
	return externalSessionDynamoKey("RUN_RECEIPT", externalSessionDigest(rows.binding, q.IdempotencyKey))
}

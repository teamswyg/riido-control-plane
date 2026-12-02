package riidoaiserver

import (
	"context"
	"log/slog"
	"time"
)

func (ops *DynamoDBAssignmentOperationStore) runExternalSessionQueue(ctx context.Context, ticker *time.Ticker, history AIAgentClientStore, authority externalJobAuthority) {
	var cursor sessionDynamoItem
	for {
		run, c := context.WithTimeout(ctx, 30*time.Second)
		creds, err := ops.credentialsProvider.Credentials(run)
		if err == nil {
			page, readErr := ops.externalPage(run, creds, "CLI_EXTERNAL_JOBS_PENDING", cursor, 20)
			err = readErr
			if err == nil {
				for _, item := range page.Items {
					if run.Err() != nil {
						break
					}
					if err := ops.applyExternalSummary(run, creds, history, authority, dynamoDBStringValue(item, "sk")); err != nil && !isDynamoDBTransactionContention(err) && run.Err() == nil {
						slog.Warn("external session job awaiting retry")
					}
				}
				cursor = page.LastEvaluatedKey
			}
		}
		c()
		if err != nil && ctx.Err() == nil {
			slog.Warn("external session queue read unavailable")
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

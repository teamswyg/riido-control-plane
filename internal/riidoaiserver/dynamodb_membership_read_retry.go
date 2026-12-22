package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"time"
)

// Retry only the atomic read. Writers must never repeat a mutation here, and
// authorization must still use a fresh, complete snapshot or fail closed.
func (s *DynamoDBAIAgentClientSnapshot) readMembershipTransaction(ctx context.Context, payload []byte, credentials AWSCredentials) ([]byte, error) {
	request := dynamoDBRequest{
		endpoint: s.endpoint, endpointHost: s.endpointHost, region: s.region,
		target: dynamoDBSnapshotTransactGetTarget, payload: payload, credentials: credentials,
		httpClient: s.httpClient, now: s.now, traceAttrs: s.snapshotLoadTraceAttrs(),
	}
	const maxAttempts = 3
	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		body, err := doDynamoDBJSON(ctx, request)
		if err == nil || !isMembershipReadConflict(err) {
			return body, err
		}
		// Record only a bounded reason and attempt count, never the AWS body.
		slog.InfoContext(ctx, "ai_agent_membership_read_conflict", "attempt", attempt)
		if attempt >= maxAttempts {
			return nil, err
		}
		// Stagger readers competing with a commit. Keep the caller's deadline.
		base := (15 * time.Millisecond) << (attempt - 1)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(base + rand.N(base)):
		}
	}
}

func isMembershipReadConflict(err error) bool {
	var api dynamoDBAPIError
	if !errors.As(err, &api) || api.service != dynamoDBService || api.statusCode != http.StatusBadRequest {
		return false
	}
	var failure struct {
		Type                string `json:"__type"`
		CancellationReasons []struct{ Code string }
	}
	if json.Unmarshal(api.body, &failure) != nil {
		return false
	}
	switch failure.Type {
	case "TransactionCanceledException", "com.amazonaws.dynamodb.v20120810#TransactionCanceledException":
	default:
		return false
	}
	conflict := false
	for _, reason := range failure.CancellationReasons {
		switch reason.Code {
		case "TransactionConflict":
			conflict = true
		case "None":
		default:
			return false
		}
	}
	return conflict
}

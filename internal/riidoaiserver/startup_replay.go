package riidoaiserver

import (
	"context"
	"errors"
)

// Only the initial reconstruction can omit superseded assignment payloads.
// Public journal readers still receive the original records. Every event,
// claim and sequence remains part of the ordered replay.
type startupReplayKey struct{}

const replayFields = "pk, sk, schema_version, operation_id, operation_type, task_id, assignment_id, operation_agent_id, agent_id, recorded_at, events_json, execution_claim_json"

func replayBefore(a, b *AssignmentOperationRecord) bool {
	left, right := assignmentOperationLastEventSeq(*a), assignmentOperationLastEventSeq(*b)
	if left != right {
		return left < right
	}
	if !a.RecordedAt.Equal(b.RecordedAt) {
		return a.RecordedAt.Before(b.RecordedAt)
	}
	return a.OperationID < b.OperationID
}

func startupReplayRecord(item map[string]map[string]string) (AssignmentOperationRecord, error) {
	if dynamoDBStringValue(item, "assignment_json") != "" {
		return assignmentOperationRecordFromDynamoDBItem(item)
	}
	r, err := decodeOperationEnvelope(item)
	if err != nil {
		return r, err
	}
	if dynamoDBStringValue(item, "pk") != dynamoDBAssignmentOperationPK || dynamoDBStringValue(item, "sk") != assignmentOperationSortKey(r) {
		return r, errors.New("invalid replay envelope key")
	}
	return r, nil
}

func (s *DynamoDBAssignmentOperationStore) hydrateStartup(ctx context.Context, creds AWSCredentials, records []AssignmentOperationRecord) error {
	latest := make(map[string]int)
	for i := range records {
		id := records[i].AssignmentID
		if j, ok := latest[id]; !ok || !replayBefore(&records[i], &records[j]) {
			latest[id] = i
		}
	}
	var pending []*AssignmentOperationRecord
	for i := range records {
		r := &records[i]
		if r.Assignment.ID != "" {
			continue
		}
		if r.ExecutionClaim != nil || latest[r.AssignmentID] == i {
			pending = append(pending, r)
		}
	}
	// Eight maximum-size rows fit in a single transaction. Read the exact
	// immutable operation, never a newer mutable state from another replica.
	for len(pending) > 0 {
		n := min(8, len(pending))
		if err := s.readReplayImages(ctx, creds, pending[:n]); err != nil {
			return err
		}
		pending = pending[n:]
	}
	for i := range records {
		r := &records[i]
		if r.Assignment.ID == "" {
			r.Assignment = records[latest[r.AssignmentID]].Assignment
		}
	}
	return nil
}

package riidoaiserver

import (
	"encoding/json"
	"fmt"
	"time"
)

func assignmentOperationRecordFromDynamoDBItem(item map[string]map[string]string) (AssignmentOperationRecord, error) {
	var assignment Assignment
	if err := json.Unmarshal([]byte(dynamoDBStringValue(item, "assignment_json")), &assignment); err != nil {
		return AssignmentOperationRecord{}, fmt.Errorf("decode assignment operation assignment_json: %w", err)
	}
	record, err := decodeOperationEnvelope(item)
	if err != nil {
		return AssignmentOperationRecord{}, err
	}
	record.Assignment = assignment
	if err := validateAssignmentOperationRecord(record); err != nil {
		return AssignmentOperationRecord{}, err
	}
	return record, nil
}

func decodeOperationEnvelope(item map[string]map[string]string) (AssignmentOperationRecord, error) {
	var events []TaskEvent
	if err := json.Unmarshal([]byte(dynamoDBStringValue(item, "events_json")), &events); err != nil {
		return AssignmentOperationRecord{}, fmt.Errorf("decode assignment operation events_json: %w", err)
	}
	recordedAt, err := time.Parse(time.RFC3339Nano, dynamoDBStringValue(item, "recorded_at"))
	if err != nil {
		return AssignmentOperationRecord{}, fmt.Errorf("decode assignment operation recorded_at: %w", err)
	}
	record := AssignmentOperationRecord{
		SchemaVersion: dynamoDBStringValue(item, "schema_version"),
		OperationID:   dynamoDBStringValue(item, "operation_id"),
		OperationType: AssignmentOperationType(dynamoDBStringValue(item, "operation_type")),
		TaskID:        dynamoDBStringValue(item, "task_id"),
		AssignmentID:  dynamoDBStringValue(item, "assignment_id"),
		AgentID:       dynamoDBStringValue(item, "operation_agent_id"),
		Events:        events,
		RecordedAt:    recordedAt,
	}
	if raw := dynamoDBStringValue(item, "execution_claim_json"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &record.ExecutionClaim); err != nil {
			return AssignmentOperationRecord{}, err
		}
	}
	if record.AgentID == "" {
		record.AgentID = dynamoDBStringValue(item, "agent_id")
	}
	return record, nil
}

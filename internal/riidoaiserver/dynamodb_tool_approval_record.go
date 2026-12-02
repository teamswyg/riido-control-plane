package riidoaiserver

import (
	"encoding/base64"
	"encoding/json"
	"errors"
)

func toolApprovalDynamoKey(taskID, assignmentID, approvalID string) map[string]map[string]string {
	return map[string]map[string]string{
		"pk": {"S": "TOOL_APPROVAL#" + taskID},
		"sk": {"S": "APPROVAL#" + base64.RawURLEncoding.EncodeToString([]byte(assignmentID)) + "#" + base64.RawURLEncoding.EncodeToString([]byte(approvalID))},
	}
}

func decodeStoredToolApproval(item map[string]map[string]string, taskID string) (storedToolApproval, error) {
	var record storedToolApproval
	if err := json.Unmarshal([]byte(item["payload"]["S"]), &record); err != nil {
		return record, errors.New("invalid tool approval record")
	}
	if err := validateStoredToolApproval(record.Request); err != nil {
		return record, err
	}
	r := record.Request
	key := toolApprovalDynamoKey(taskID, r.AssignmentID, r.ApprovalID)
	if r.TaskID != taskID || item["pk"]["S"] != key["pk"]["S"] || item["sk"]["S"] != key["sk"]["S"] {
		return record, errors.New("tool approval record scope mismatch")
	}
	if record.Decision != nil {
		d := record.Decision
		if err := validateStoredToolApprovalDecision(*d); err != nil {
			return record, err
		}
		status := ApprovalDenied
		if d.Decision == ApprovalDecisionApprove {
			status = ApprovalApproved
		}
		if d.AssignmentID != r.AssignmentID || d.ApprovalID != r.ApprovalID || r.Status != status {
			return record, errors.New("tool approval decision scope or status mismatch")
		}
	} else if r.Status == ApprovalApproved || r.Status == ApprovalDenied {
		return record, errors.New("tool approval decision is missing")
	}
	return record, nil
}

package riidoaiserver

import (
	"encoding/json"
	"errors"
	"strings"
)

func isToolApprovalWriteConflict(err error) bool {
	var api dynamoDBAPIError
	if !errors.As(err, &api) {
		return false
	}
	var failure struct {
		Type                string `json:"__type"`
		CancellationReasons []struct{ Code string }
	}
	if json.Unmarshal(api.body, &failure) != nil {
		return false
	}
	if !strings.HasSuffix(failure.Type, "TransactionCanceledException") {
		return false
	}
	conflict := false
	for _, reason := range failure.CancellationReasons {
		switch reason.Code {
		case "ConditionalCheckFailed", "TransactionConflict":
			conflict = true
		case "None":
		default:
			return false
		}
	}
	return conflict
}

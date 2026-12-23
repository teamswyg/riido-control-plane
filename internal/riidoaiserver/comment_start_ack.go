package riidoaiserver

import (
	"log"
	"strings"
	"time"

	"github.com/teamswyg/riido-contracts/assignment"
	"github.com/teamswyg/riido-contracts/metadatakeys"
)

// A comment's daemon handshake is not a conversation message. The Store
// already fenced the live lease and committed the assignment and receipt.
// Keep the existing pending comment until the first visible event (even
// failure before Running). That event must still repair its source and
// project synchronously. No background write can reorder Ready after it.
func (s Server) internalCommentStart(req AgentEventRequest, response AgentEventResponse) bool {
	store, ok := s.assignment.(*Store)
	if !ok {
		return false
	}
	if _, ok := store.operationStore.(AssignmentProjectionReader); !ok {
		return false
	}
	run, event := response.Assignment, response.Event
	if run == nil || run.State != AssignmentReady || event.State != AssignmentReady ||
		!isCommentRun(*run) ||
		event.AssignmentID != run.ID || event.TaskID != run.TaskID || event.AgentID != run.AgentID || event.Seq <= 0 {
		return false
	}
	if event.Type == EventRiidoLog && assignment.RecoveryContextFromMetadata(event.Metadata) != nil {
		// Preflight recovery has its own durable watermark and no UI projection.
		return true
	}
	key := req.Metadata[metadatakeys.AssignmentEventKey.String()]
	return req.State == AssignmentReady && req.EventType == EventAssignmentReady && event.Type == EventAssignmentReady &&
		req.Message == "daemon ready" && req.ProviderSessionID == "" && req.ConfirmationReason == "" &&
		len(req.Metadata) == 2 && strings.HasPrefix(key, "ready:") && event.Metadata[metadatakeys.AssignmentEventKey.String()] == key &&
		run.LeaseToken != "" && req.Metadata["lease_token"] == run.LeaseToken
}

func logCommentStart(response AgentEventResponse, received, committed time.Time) {
	log.Printf("event=comment_start_committed assignment_ref=%q recorded_ms=%d event_seq=%d event_type=%q assignment_commit_ms=%d assignment_age_ms=%d",
		providerHealthDeviceRef(response.Event.AssignmentID), response.Event.At.UnixMilli(), response.Event.Seq, response.Event.Type, committed.Sub(received).Milliseconds(), committed.Sub(response.Assignment.CreatedAt).Milliseconds())
}

func isCommentRun(run Assignment) bool {
	return strings.HasPrefix(run.RequestID, "comment:") && strings.HasPrefix(run.ID, "asn-request-")
}

// Publication may finish after Running. Correlate the original intake timestamp
// with the journal clock, not the time the two log lines appear.
func logCommentAdmission(id string, started time.Time) {
	if strings.HasPrefix(id, "asn-request-") {
		log.Printf("event=comment_start_intake assignment_ref=%q received_ms=%d", providerHealthDeviceRef(id), started.UnixMilli())
	}
}

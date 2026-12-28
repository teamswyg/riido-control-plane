package riidoaiserver

import "github.com/teamswyg/riido-contracts/metadatakeys"

// A daemon that finished before observing a stop retries its immutable completion
// until acknowledged. The stop wins. Only publish cancellation, never the late
// result, its side effects or its provider session. This is not a termination proof.
func completionAfterStop(current Assignment, req AgentEventRequest) AgentEventRequest {
	if req.EventType != EventAssignmentCompleted || req.State != AssignmentCompleted ||
		current.LeaseToken == "" || !retainedAssignmentEventACK(req) {
		return req
	}
	if token := req.Metadata["lease_token"]; token != "" && token != current.LeaseToken {
		return req
	}
	key := metadatakeys.AssignmentEventKey.String()
	req.EventType, req.State = EventAssignmentCancelled, AssignmentCancelled
	req.Message = "assignment cancelled"
	req.ProviderSessionID = ""
	req.Metadata = map[string]string{key: req.Metadata[key]}
	return req
}

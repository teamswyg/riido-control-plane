package riidoaiserver

// Only a terminal recovery decision establishes that preflight stopped. An
// intermediate checking/backoff receipt can precede a successful dispatch.
func confirmedCodexPreStartFailure(p AssignmentProjection, req *AssignRequest) bool {
	r := p.Recovery
	if r == nil || len(r.Receipts) == 0 || p.Assignment.RuntimeProvider != "codex" || req.RuntimeProvider != "codex" {
		return false
	}
	c := r.Context
	if c.Provider != "codex" || c.OutcomeCertainty != "not_started" || (c.State != "unavailable" && c.State != "user_action_required") {
		return false
	}
	last := r.Receipts[len(r.Receipts)-1]
	return (last.State == AssignmentReady || last.State == AssignmentLeased) && last.Seq > 0 && last.Seq < p.LastEventSeq
}

// A provider that rejected the sign-in never ran the request (RIID-9350). With
// no pinned session (checked by the caller), a reply after signing in again
// replays the request once in a linked execution.
func providerRejectedSignIn(thread AIAgentTaskThreadRecord, history AIAgentTaskThreadHistoryCollectionResponse) bool {
	for _, row := range history.Threads {
		if row.ThreadID == thread.ThreadID && row.AssignmentID == thread.AssignmentID {
			return row.FailureDiagnostics != nil && row.FailureDiagnostics.FailureCategory == providerAuthFailureCategory
		}
	}
	return false
}

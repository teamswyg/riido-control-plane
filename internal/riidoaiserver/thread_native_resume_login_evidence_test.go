package riidoaiserver

import (
	"errors"
	"testing"
)

func TestProviderLoginRestartRequiresMatchingTerminalFailure(t *testing.T) {
	for name, mutate := range map[string]func(*AssignmentProjection){
		"missing event": func(p *AssignmentProjection) { p.TerminalEvent = nil },
		"stale event":   func(p *AssignmentProjection) { p.LastEventSeq++ },
		"other run":     func(p *AssignmentProjection) { p.TerminalEvent.AssignmentID = "another-run" },
		"other task":    func(p *AssignmentProjection) { p.TerminalEvent.TaskID = "another-task" },
		"other agent":   func(p *AssignmentProjection) { p.TerminalEvent.AgentID = "another-agent" },
		"wrong type":    func(p *AssignmentProjection) { p.TerminalEvent.Type = EventRiidoLog },
		"wrong state":   func(p *AssignmentProjection) { p.TerminalEvent.State = AssignmentCompleted },
		"completed run": func(p *AssignmentProjection) { p.Assignment.State = AssignmentCompleted },
	} {
		t.Run(name, func(t *testing.T) {
			_, source, _, _, _ := nativeResumeScopeFixture(t)
			failAtProviderLogin(source, providerAuthFailureCategory, "Sign in again.")
			mutate(&source.projection)
			if previousFailedAtProviderLogin(source.projection) {
				t.Fatal("unrelated terminal evidence allowed a fresh execution")
			}
		})
	}
}

func TestProviderLoginRetryIgnoresProjectedAuthDiagnostics(t *testing.T) {
	s, source, thread, principal, req := nativeResumeScopeFixture(t)
	failAtProviderLogin(source, "provider_result_failed", "A tool failed.")
	source.projection.Assignment.ProviderSessionID = ""
	thread.AssignmentState = AgentAssignmentStateFailed
	history := AIAgentTaskThreadHistoryCollectionResponse{Threads: []AIAgentTaskThreadHistoryRecord{{
		ThreadID: thread.ThreadID, AssignmentID: thread.AssignmentID,
		FailureDiagnostics: &AIAgentTaskThreadFailureDiagnostics{FailureCategory: providerAuthFailureCategory},
	}}}
	retry, err := s.preparePreStartRetry(t.Context(), principal, thread, history, &req, nil, "Continue the sample task.")
	if err != nil || retry || req.RequestID != "" {
		t.Fatal("projected diagnostics overrode durable terminal evidence", err)
	}
	_, restart, err := s.planThreadNativeResume(t.Context(), principal, thread, &req, "user-1")
	if !errors.Is(err, errNativeSessionUnavailable) || restart || req.ResumeSessionID != "" {
		t.Fatal("ordinary unpinned failure started a fresh execution", err)
	}
}

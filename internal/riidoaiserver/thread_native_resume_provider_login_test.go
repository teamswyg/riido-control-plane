package riidoaiserver

import (
	"testing"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

func failAtProviderLogin(source *nativeResumeProjectionStore, category, message string) {
	previous := &source.projection.Assignment
	previous.State = AssignmentFailed
	event := TaskEvent{Seq: 3, TaskID: previous.TaskID, AssignmentID: previous.ID, AgentID: previous.AgentID, Type: EventAssignmentFailed, State: AssignmentFailed, Message: message, Metadata: map[string]string{}}
	event.Metadata[metadatakeys.AssignmentFailureCategory.String()] = category
	source.projection.LastEventSeq = event.Seq
	source.projection.TerminalEvent = &event
}

func TestNativeFollowupAfterProviderLoginFailure(t *testing.T) {
	for _, tc := range []struct {
		name, category, message, priorResume string
		restart, withoutSession              bool
	}{
		{name: "category", category: providerAuthFailureCategory, restart: true},
		{name: "without pin", category: providerAuthFailureCategory, restart: true, withoutSession: true},
		{name: "raw auth error", message: "Failed to authenticate. API Error: 401", restart: true},
		{name: "legacy guidance", category: "provider_result_failed", message: "Run `claude auth login` and retry.", restart: true},
		{name: "legacy error", message: "Not logged in. Please run /login", restart: true},
		{name: "resumed run", category: providerAuthFailureCategory, priorResume: "selected-native"},
		{name: "resumed run without pin", category: providerAuthFailureCategory, priorResume: "selected-native", withoutSession: true},
		{name: "ordinary failure", category: "provider_result_failed", message: "tool failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, source, thread, principal, req := nativeResumeScopeFixture(t)
			failAtProviderLogin(source, tc.category, tc.message)
			source.projection.Assignment.ResumeSessionID = tc.priorResume
			if tc.withoutSession {
				source.projection.Assignment.ProviderSessionID = ""
			}
			wantResume := "selected-native"
			if tc.restart {
				wantResume = ""
			}
			since, restart, err := s.planThreadNativeResume(t.Context(), principal, thread, &req, "user-1")
			if err != nil || restart != tc.restart || req.ResumeSessionID != wantResume || !since.IsZero() {
				t.Fatalf("restart=%v resume=%q since=%v err=%v", restart, req.ResumeSessionID, since, err)
			}
			if tc.restart && req.RequestID != workspaceRetryRequestPrefix+sha256Hex([]byte(source.projection.Assignment.ID)) {
				t.Fatal("login retry did not retain its failed-assignment identity")
			}
			req.ResumeSessionID = ""
			if _, err := s.applyThreadNativeResume(t.Context(), principal, thread, &req, "user-1"); err != nil || req.ResumeSessionID != wantResume {
				t.Fatalf("thread message resume=%q err=%v, want %q", req.ResumeSessionID, err, wantResume)
			}
		})
	}
}

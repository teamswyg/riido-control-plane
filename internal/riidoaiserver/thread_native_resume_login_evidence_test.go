package riidoaiserver

import "testing"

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

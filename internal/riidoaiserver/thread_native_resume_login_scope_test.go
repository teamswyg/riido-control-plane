package riidoaiserver

import "testing"

func TestProviderLoginRetryStillValidatesNativeScope(t *testing.T) {
	for _, name := range []string{"model", "provider", "worktree", "runtime", "owner", "requester", "task", "workspace", "agent"} {
		t.Run(name, func(t *testing.T) {
			s, source, thread, principal, req := nativeResumeScopeFixture(t)
			failAtProviderLogin(source, providerAuthFailureCategory, "Sign in again.")
			switch name {
			case "model":
				req.ModelID = "different-model"
			case "provider":
				req.RuntimeProvider = "claude"
			case "worktree":
				source.projection.Assignment.Worktree = &AssignmentWorktree{BranchName: "original"}
				req.Worktree = &AssignmentWorktree{BranchName: "different"}
			case "runtime":
				binding, runtime, err := s.resolveAgentRuntimeFact(req.AgentID)
				if err != nil {
					t.Fatal(err)
				}
				runtime.RuntimeID = "different-runtime"
				s.aiAgent = mismatchedNativeRuntimeStore{s.aiAgent, binding, runtime}
			case "owner":
				thread.AgentSnapshot.OwnerPrincipalID = "different-owner"
			case "requester":
				source.projection.Assignment.CreatedBy = "another-member"
			case "task":
				source.projection.Assignment.TaskID = "different-task"
			case "workspace":
				req.WorkspaceID = "different-workspace"
			case "agent":
				req.AgentID = "different-agent"
			}
			_, restart, err := s.planThreadNativeResume(t.Context(), principal, thread, &req, "user-1")
			if err == nil || restart || req.ResumeSessionID != "" {
				t.Fatal("login retry bypassed native scope validation")
			}
		})
	}
}

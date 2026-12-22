package riidoaiserver

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCommentFollowupAfterProviderLoginFailureKeepsConversation(t *testing.T) {
	for _, tc := range []struct {
		name, category, pin string
		conflict            bool
	}{
		{name: "login without pin", category: providerAuthFailureCategory},
		{name: "login with pin", category: providerAuthFailureCategory, pin: "login-only-session"},
		{name: "ordinary without pin", category: "provider_result_failed", conflict: true},
		{name: "ordinary with pin", category: "provider_result_failed", pin: "existing-session"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, source, thread, principal, req := nativeResumeScopeFixture(t)
			failAtProviderLogin(source, tc.category, "Provider request failed.")
			source.projection.Assignment.ProviderSessionID = tc.pin
			client := s.aiAgent.(*DevelopmentAIAgentClientStore)
			thread.ConversationID = "comment:sample-root"
			thread.AssignmentState = AgentAssignmentStateFailed
			thread.WorkStatus = AgentWorkStatusFailed
			thread.StartedAt = time.Now().Add(-time.Hour)
			client.taskThreads[thread.TaskID] = []AIAgentTaskThreadRecord{thread}
			client.taskThreadMessages[thread.ThreadID] = []AIAgentTaskThreadHistoryMessage{{MessageID: "old", Role: AIAgentTaskThreadMessageRoleAgent, Body: "previous login guidance", ObservedAt: thread.StartedAt}}
			evidence := verifiedCommentDelivery{RootCommentID: "sample-root", CommentCreatedAt: thread.StartedAt.Add(time.Minute), CommentID: "retry-reply", TaskID: thread.TaskID, AgentID: thread.AgentID}
			evidence.ConversationMessages = []verifiedCommentContextMessage{{ID: "first-request", Body: "please fix the sample widget", CreatedAt: thread.StartedAt}}
			publication := AssignAIAgentTaskRequest{Instruction: "try again after signing in"}
			err := s.prepareCommentConversation(t.Context(), principal, evidence, &publication, &req, "user-1")
			if tc.conflict {
				if !isNativeSessionConflict(err) && !errors.Is(err, ErrAIAgentTaskThreadConflict) {
					t.Fatalf("ordinary unpinned failure err=%v, want conflict", err)
				}
				return
			}
			wantResume := ""
			if tc.category != providerAuthFailureCategory {
				wantResume = tc.pin
			}
			if err != nil || req.ResumeSessionID != wantResume {
				t.Fatalf("same-conversation retry resume=%q err=%v", req.ResumeSessionID, err)
			}
			if publication.conversationID != "comment:sample-root" || publication.parentThreadID != thread.ThreadID {
				t.Fatal("follow-up left the conversation")
			}
			if wantResume == "" && (!strings.Contains(req.Prompt, "previous login guidance") || !strings.Contains(req.Prompt, "please fix the sample widget")) {
				t.Fatal("fresh run lost the conversation context")
			}
		})
	}
}

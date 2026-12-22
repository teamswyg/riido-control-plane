package riidoaiserver

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCommentFollowupAfterProviderLoginFailureKeepsConversation(t *testing.T) {
	for _, category := range []string{providerAuthFailureCategory, "provider_result_failed"} {
		t.Run(category, func(t *testing.T) {
			s, source, thread, principal, req := nativeResumeScopeFixture(t)
			req.RequestID = "comment:sample-event"
			failAtProviderLogin(source, category, "Sign in to the provider again.")
			source.projection.Assignment.ProviderSessionID = ""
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
			if category != providerAuthFailureCategory {
				if !isNativeSessionConflict(err) && !errors.Is(err, ErrAIAgentTaskThreadConflict) {
					t.Fatalf("ordinary unpinned failure err=%v, want conflict", err)
				}
				return
			}
			if err != nil || req.ResumeSessionID != "" {
				t.Fatalf("same-conversation retry resume=%q err=%v", req.ResumeSessionID, err)
			}
			if req.RequestID != "comment:sample-event" {
				t.Fatal("login retry changed the durable comment event identity")
			}
			if publication.conversationID != "comment:sample-root" || publication.parentThreadID != thread.ThreadID {
				t.Fatal("follow-up left the conversation")
			}
			if !strings.Contains(req.Prompt, "previous login guidance") || !strings.Contains(req.Prompt, "please fix the sample widget") {
				t.Fatal("fresh run lost the conversation context")
			}
		})
	}
}

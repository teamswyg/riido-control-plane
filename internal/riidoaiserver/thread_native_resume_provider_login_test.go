package riidoaiserver

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/teamswyg/riido-contracts/metadatakeys"
)

// The previous run failed at provider login after the provider had already
// announced (and the daemon pinned) a session that holds no task history.
func failAtProviderLogin(source *nativeResumeProjectionStore, category, message string) {
	previous := &source.projection.Assignment
	previous.State = AssignmentFailed
	event := TaskEvent{Seq: 3, TaskID: previous.TaskID, AssignmentID: previous.ID, AgentID: previous.AgentID, Type: EventAssignmentFailed, State: AssignmentFailed, Message: message, Metadata: map[string]string{}}
	if category != "" {
		event.Metadata[metadatakeys.AssignmentFailureCategory.String()] = category
	}
	source.projection.LastEventSeq = event.Seq
	source.projection.TerminalEvent = &event
}

func TestNativeFollowupAfterProviderLoginFailureStartsFreshRun(t *testing.T) {
	for _, tc := range []struct {
		name, category, message, priorResume, foreignTask string
		wantRestart, withoutSession                       bool
		wantResume                                        string
		wantErr                                           error
	}{
		{name: "login category", category: providerAuthFailureCategory, message: "Sign in to the provider again.", wantRestart: true},
		{name: "login without a session pin", category: providerAuthFailureCategory, wantRestart: true, withoutSession: true},
		{name: "login message", message: "Failed to authenticate. API Error: 401", wantRestart: true},
		{name: "login guidance without category", message: "Sign-in required. Run `claude auth login` and try again.", wantRestart: true},
		{name: "not logged in without category", message: "Not logged in. Please run /login", wantRestart: true},
		{name: "resumed run keeps its earlier session", category: providerAuthFailureCategory, priorResume: "selected-native", wantResume: "selected-native"},
		{name: "ordinary failure still resumes", category: "provider_result_failed", message: "tool failed", wantResume: "selected-native"},
		{name: "foreign task stays forbidden", category: providerAuthFailureCategory, foreignTask: "foreign-task", wantErr: ErrAuthorizationForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, source, thread, principal, req := nativeResumeScopeFixture(t)
			failAtProviderLogin(source, tc.category, tc.message)
			source.projection.Assignment.ResumeSessionID = tc.priorResume
			if tc.withoutSession {
				source.projection.Assignment.ProviderSessionID = ""
			}
			if tc.foreignTask != "" {
				source.projection.Assignment.TaskID = tc.foreignTask
			}
			owner := s.aiAgent.(*DevelopmentAIAgentClientStore).agents[req.AgentID].OwnerPrincipalID
			_, restart, err := s.planThreadNativeResume(t.Context(), principal, thread, &req, owner)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) || restart || req.ResumeSessionID != "" {
					t.Fatalf("restart=%v resume=%q err=%v, want %v", restart, req.ResumeSessionID, err, tc.wantErr)
				}
				return
			}
			if err != nil || restart != tc.wantRestart || req.ResumeSessionID != tc.wantResume {
				t.Fatalf("restart=%v resume=%q err=%v, want restart=%v resume=%q", restart, req.ResumeSessionID, err, tc.wantRestart, tc.wantResume)
			}
			req.ResumeSessionID = ""
			if _, err := s.applyThreadNativeResume(t.Context(), principal, thread, &req, owner); err != nil || req.ResumeSessionID != tc.wantResume {
				t.Fatalf("thread message follow-up resume=%q err=%v, want %q", req.ResumeSessionID, err, tc.wantResume)
			}
		})
	}
}

func TestProviderLoginRestartRequiresMatchingLatestTerminalFailure(t *testing.T) {
	for name, mutate := range map[string]func(*AssignmentProjection){
		"missing terminal event": func(p *AssignmentProjection) { p.TerminalEvent = nil },
		"stale terminal event":   func(p *AssignmentProjection) { p.LastEventSeq++ },
		"another assignment":     func(p *AssignmentProjection) { p.TerminalEvent.AssignmentID = "another-run" },
		"another task":           func(p *AssignmentProjection) { p.TerminalEvent.TaskID = "another-task" },
		"another agent":          func(p *AssignmentProjection) { p.TerminalEvent.AgentID = "another-agent" },
		"different event type":   func(p *AssignmentProjection) { p.TerminalEvent.Type = EventRiidoLog },
		"different event state":  func(p *AssignmentProjection) { p.TerminalEvent.State = AssignmentCompleted },
		"cancelled assignment": func(p *AssignmentProjection) {
			p.Assignment.State = AssignmentCancelled
			p.TerminalEvent.State = AssignmentCancelled
			p.TerminalEvent.Type = EventAssignmentCancelled
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, source, _, _, _ := nativeResumeScopeFixture(t)
			failAtProviderLogin(source, providerAuthFailureCategory, "Sign in to the provider again.")
			mutate(&source.projection)
			if previousFailedAtProviderLogin(source.projection) {
				t.Fatal("unrelated terminal evidence authorized a fresh execution")
			}
		})
	}
}

func TestCommentFollowupAfterProviderLoginFailureContinuesInSameThread(t *testing.T) {
	for _, name := range []string{"login failure", "unpinned ordinary failure"} {
		t.Run(name, func(t *testing.T) {
			s, source, thread, principal, req := nativeResumeScopeFixture(t)
			if name == "login failure" {
				failAtProviderLogin(source, providerAuthFailureCategory, "Sign in to the provider again.")
			} else {
				failAtProviderLogin(source, "provider_result_failed", "tool failed")
				source.projection.Assignment.ProviderSessionID = ""
			}
			client := s.aiAgent.(*DevelopmentAIAgentClientStore)
			thread.ConversationID = "comment:root"
			thread.AssignmentState = AgentAssignmentStateFailed
			thread.WorkStatus = AgentWorkStatusFailed
			thread.StartedAt = time.Now().Add(-time.Hour)
			client.taskThreads[thread.TaskID] = []AIAgentTaskThreadRecord{thread}
			client.taskThreadMessages[thread.ThreadID] = []AIAgentTaskThreadHistoryMessage{{MessageID: "old", Role: AIAgentTaskThreadMessageRoleAgent, Body: "previous login guidance", ObservedAt: thread.StartedAt}}
			evidence := verifiedCommentDelivery{RootCommentID: "root", CommentCreatedAt: thread.StartedAt.Add(time.Minute), CommentID: "retry-reply", TaskID: thread.TaskID, AgentID: thread.AgentID}
			evidence.ConversationMessages = []verifiedCommentContextMessage{{ID: "first-request", Body: "please fix the sample widget", CreatedAt: thread.StartedAt}}
			publication := AssignAIAgentTaskRequest{Instruction: "try again after signing in"}
			err := s.prepareCommentConversation(t.Context(), principal, evidence, &publication, &req, "user-1")
			if name != "login failure" {
				if !isNativeSessionConflict(err) && !errors.Is(err, ErrAIAgentTaskThreadConflict) {
					t.Fatalf("unpinned ordinary failure err=%v, want a new-conversation conflict", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("same-thread follow-up after login failure was rejected: %v", err)
			}
			if req.ResumeSessionID != "" {
				t.Fatalf("resumed the session of a run that never passed login: %q", req.ResumeSessionID)
			}
			if publication.conversationID != "comment:root" || publication.parentThreadID != thread.ThreadID {
				t.Fatalf("follow-up left the thread: conversation=%q parent=%q", publication.conversationID, publication.parentThreadID)
			}
			if !strings.Contains(req.Prompt, "previous login guidance") || !strings.Contains(req.Prompt, "please fix the sample widget") {
				t.Fatal("fresh run lost the thread context")
			}
		})
	}
}

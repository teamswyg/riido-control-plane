package riidoaiserver

import (
	"context"
	"testing"
)

func consentPrincipal() AuthorizationResult {
	return AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
}

func consentThreadRecord(t *testing.T, f *nativeResumeHTTPFixture, threadID string) AIAgentTaskThreadRecord {
	t.Helper()
	threads, err := f.client.ListAIAgentTaskThreads(context.Background(), consentPrincipal(), "task-new")
	if err != nil {
		t.Fatal(err)
	}
	for _, thread := range threads.Threads {
		if thread.ThreadID == threadID {
			return thread
		}
	}
	t.Fatalf("thread %s not found", threadID)
	return AIAgentTaskThreadRecord{}
}

package riidoaiserver

import (
	"fmt"
	"testing"
)

func TestPendingHandoffEnumerationIsBoundedAndNeverReplaysOldFailures(t *testing.T) {
	f := pendingBusyCommentFixture(t)
	source := f.threads(t)[0]
	for i := range 5 {
		row := source
		row.ThreadID = fmt.Sprintf("pending-%02d", i)
		row.CommentInvocation = copyCommentInvocation(source.CommentInvocation)
		f.client.taskThreads[f.source.TaskID] = append(f.client.taskThreads[f.source.TaskID], row)
	}
	f.client.taskThreads[f.source.TaskID][0].CommentInvocation.Outcomes["target:agent-owned-codex"] = "continuation_unavailable"
	seen := 0
	cursor := ""
	for {
		events, next, err := f.client.DevelopmentAIAgentClientStore.listPendingCommentInvocations(t.Context(), cursor, 2)
		if err != nil || len(events) > 2 {
			t.Fatal("invalid batch", err)
		}
		seen += len(events)
		if next == "" {
			break
		}
		if next <= cursor {
			t.Fatal("cursor did not advance")
		}
		cursor = next
	}
	if seen != 5 {
		t.Fatalf("enumerated %d; historical failure must not replay", seen)
	}
}

package riidoaiserver

import "testing"

// Another execution of the same Agent may already have an active thread. A
// comment execution with its own link must not take that thread over.
func TestCommentThreadLinkDoesNotReuseAnotherActiveThread(t *testing.T) {
	for _, path := range []string{"event", "progress"} {
		t.Run(path, func(t *testing.T) {
			store := NewDevelopmentAIAgentClientStore()
			evidence, request := commentThreadLinkFixture()
			other := recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, "asn-other")
			if _, _, err := store.RegisterCommentThreadLink(t.Context(), evidence.TaskID, "asn-linked", request); err != nil {
				t.Fatal(err)
			}
			if path == "event" {
				recordRunningEventThread(t, store, evidence.TaskID, evidence.AgentID, "asn-linked")
			} else {
				batch := AgentThreadProgressBatchRequest{AssignmentID: "asn-linked", TaskID: evidence.TaskID, Lines: []AgentThreadProgressLine{{Seq: 1, Message: "reading"}}}
				if _, err := store.RecordAIAgentThreadProgress(t.Context(), evidence.AgentID, batch); err != nil {
					t.Fatal(err)
				}
			}
			store.mu.Lock()
			defer store.mu.Unlock()
			linked, ok := store.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, "asn-linked")
			kept, keptOK := store.taskThreadForAssignmentLocked(evidence.TaskID, evidence.AgentID, "asn-other")
			if !ok || !keptOK || linked.ThreadID == other.ThreadID || linked.ConversationID != "comment:root" || kept.ThreadID != other.ThreadID {
				t.Fatalf("linked update took over another thread: linked=%+v other=%+v", linked, kept)
			}
		})
	}
}

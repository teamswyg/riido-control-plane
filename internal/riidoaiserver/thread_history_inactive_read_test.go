package riidoaiserver

import (
	"context"
	"reflect"
	"testing"
)

func TestInactiveThreadHistoryUsesSameSnapshotForReconcileAndRead(t *testing.T) {
	fixture := newMembershipNativeScenario(t, "history-completed-read")
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	action, err := fixture.client.AssignAIAgentTask(t.Context(), principal, fixture.taskID, AssignAIAgentTaskRequest{
		AgentID: "agent-owned-codex", AssignmentID: "history-completed-assignment",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.client.CreateAIAgentTaskThreadMessage(t.Context(), principal, fixture.taskID, action.ThreadID, CreateAIAgentTaskThreadMessageRequest{
		Body: "finished conversation follow-up", SourceMessageID: "history-completed-message",
	}); err != nil {
		t.Fatal(err)
	}
	completed := TaskEvent{
		TaskID: fixture.taskID, AssignmentID: action.AssignmentID, AgentID: action.AgentID,
		State: AssignmentCompleted, Type: EventAssignmentCompleted, Message: "completed fixture result",
	}
	if err := fixture.client.RecordAIAgentAssignmentEvent(t.Context(), action.AgentID, AgentEventRequest{}, completed); err != nil {
		t.Fatal(err)
	}
	reader := historyProjectionReaderFunc(func(context.Context, string) (AssignmentProjection, bool, error) {
		t.Fatal("completed history queried an active assignment projection")
		return AssignmentProjection{}, false, nil
	})
	for _, viewer := range []AuthorizationResult{principal, {PrincipalID: "user-2", WorkspaceID: "another-workspace"}} {
		var inactive threadHistoryInactiveRead
		changed, err := fixture.client.reconcileThreadHistoryProjections(t.Context(), viewer, fixture.taskID, reader, &inactive)
		if changed || err != nil || !inactive.ready || inactive.err != nil {
			t.Fatalf("inactive history not projected: changed=%t ready=%t reconcile=%v read=%v", changed, inactive.ready, err, inactive.err)
		}
		want, err := fixture.client.ListAIAgentTaskThreadHistory(t.Context(), viewer, fixture.taskID)
		if err != nil || !reflect.DeepEqual(want, inactive.response) {
			t.Fatalf("combined read differs from existing history projection: %v", err)
		}
		if viewer.PrincipalID == principal.PrincipalID {
			thread := historyThreadByID(t, inactive.response, action.ThreadID)
			if !historyMessagesContainUserBody(thread.Messages, "finished conversation follow-up") {
				t.Fatal("completed history omitted its stored message")
			}
		}
	}
}

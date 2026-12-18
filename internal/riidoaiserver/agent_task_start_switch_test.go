package riidoaiserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAgentRunStartReportIsOffUnlessEnabled(t *testing.T) {
	called := make(chan struct{}, 1)
	endpoint := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called <- struct{}{} }))
	defer endpoint.Close()
	event := withEvent(TaskEvent{WorkspaceID: "ws", TaskID: "task", CreatedBy: "requester"}, EventAssignmentRunning, AssignmentRunning)
	config := ServerConfig{CommentDelivery: CommentDeliveryConfig{EvidenceBaseURL: endpoint.URL, Key: "key"}}
	NewServer(config).scheduleAgentTaskStart(context.Background(), event)
	select {
	case <-called:
		t.Fatal("reported while disabled")
	case <-time.After(200 * time.Millisecond):
	}
	config.AgentTaskStart = true
	NewServer(config).scheduleAgentTaskStart(context.Background(), event)
	select {
	case <-called:
	case <-time.After(3 * time.Second):
		t.Fatal("enabled server did not report the run start")
	}
}

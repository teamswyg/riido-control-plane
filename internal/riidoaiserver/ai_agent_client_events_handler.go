package riidoaiserver

import (
	"context"
	"net/http"
)

func (s Server) handleAIAgentClientEvents(w http.ResponseWriter, r *http.Request) {
	if s.aiAgent == nil {
		writeError(w, http.StatusServiceUnavailable, "ai agent client store is not configured")
		return
	}
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}
	if id := r.URL.Query().Get("dashboard_agent_id"); id != "" {
		s.handleDashboardStream(w, r, id)
		return
	}
	if r.URL.Query().Get("notifications") == "1" {
		s.handleTaskNotificationStream(w, r)
		return
	}
	principal, ok := s.authorizeAIAgentClient(w, r, AuthorizationRequest{Resource: AuthorizationResourceAIAgentClient, Action: AuthorizationActionStream})
	if !ok {
		return
	}
	if r.URL.Query().Get("sync") == "1" {
		if client, ok := s.aiAgent.(*PersistentAIAgentClientStore); ok {
			if native, ok := client.snapshotStore.(*DynamoDBAIAgentClientSnapshot); ok && native != nil {
				if _, covered := s.assignment.(AssignmentProjectionReader); covered {
					s.serveCommittedSnapshotStream(w, r, principal)
					return
				}
			}
		}
	}
	var (
		events []ClientStreamEvent
		live   <-chan ClientStreamEvent
		cancel func()
		err    error
	)
	if subscriber, ok := s.aiAgent.(AIAgentClientEventSubscriber); ok {
		events, live, cancel, err = subscriber.SubscribeAIAgentClientEvents(r.Context(), principal)
		if cancel != nil {
			defer cancel()
		}
	} else {
		events, err = s.aiAgent.AIAgentClientEvents(r.Context(), principal)
	}
	if err != nil {
		writeAIAgentClientError(w, err)
		return
	}
	events = aiAgentClientReplayEventsAfterLastEventID(events, r.Header.Get("Last-Event-ID"))
	serveAIAgentClientEventStream(w, r, events, live, func(ctx context.Context, event ClientStreamEvent) (ClientStreamEvent, bool) {
		return s.clientEventForDelivery(r.WithContext(ctx), principal, event)
	})
}

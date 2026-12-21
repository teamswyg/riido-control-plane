package riidoaiserver

func (s *DevelopmentAIAgentClientStore) appendClientEventLocked(eventType string, payload any) ClientStreamEvent {
	event := s.appendClientEventWithoutFanoutLocked(eventType, payload)
	if s.stagedClientEvents != nil { // A persistent projection fans out after its commit.
		s.stagedClientEvents.events = append(s.stagedClientEvents.events, event)
		return event
	}
	s.fanoutClientEventLocked(event)
	return event
}

func (s *DevelopmentAIAgentClientStore) appendClientEventWithoutFanoutLocked(eventType string, payload any) ClientStreamEvent {
	event := ClientStreamEvent{
		Seq:       s.nextClientEventSeqLocked(),
		EventType: eventType,
		Payload:   payload,
	}
	s.events = appendRetainedClientReplayEvent(s.events, event)
	return event
}

func (s *DevelopmentAIAgentClientStore) fanoutClientEventLocked(event ClientStreamEvent) {
	fanoutEvent, progressFanout := clientEventForLiveFanout(event)
	cache := subscriberEventCache{}
	for id, subscriber := range s.subscribers {
		if subscriber.dashboardAgentID != "" {
			s.deliverDashboardEventLocked(id, subscriber, event)
			continue
		}
		visible, ok := cache.eventFor(s, subscriber, event, fanoutEvent, progressFanout)
		if !ok {
			continue
		}
		subscriber = deliverAIAgentClientEvent(subscriber, visible)
		s.subscribers[id] = subscriber
	}
}

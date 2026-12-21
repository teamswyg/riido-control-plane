package riidoaiserver

import (
	"context"
	"slices"
)

// stagedClientEvents holds events a persistent projection appended without
// fanning out, so subscribers see only the attempt whose snapshot committed.
type stagedClientEvents struct{ events []ClientStreamEvent }

type stagedClientEventsKey struct{}

func withStagedClientEvents(ctx context.Context) (context.Context, *stagedClientEvents) {
	staged := &stagedClientEvents{}
	return context.WithValue(ctx, stagedClientEventsKey{}, staged), staged
}

func (s *DevelopmentAIAgentClientStore) appendStageableClientEventLocked(ctx context.Context, eventType string, payload any) {
	staged, _ := ctx.Value(stagedClientEventsKey{}).(*stagedClientEvents)
	if staged == nil {
		s.appendClientEventLocked(eventType, payload)
		return
	}
	staged.events = append(staged.events, s.appendClientEventWithoutFanoutLocked(eventType, payload))
}

// settleStagedClientEvents fans out a committed attempt's events, or drops a
// failed attempt's events from the replay buffer as if they never happened.
func (s *DevelopmentAIAgentClientStore) settleStagedClientEvents(staged *stagedClientEvents, committed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, event := range staged.events {
		if committed {
			s.fanoutClientEventLocked(event)
			continue
		}
		s.events = slices.DeleteFunc(s.events, func(e ClientStreamEvent) bool { return e.Seq == event.Seq })
	}
	staged.events = nil
}

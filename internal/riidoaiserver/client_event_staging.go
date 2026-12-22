package riidoaiserver

import (
	"context"
	"slices"
)

// stagedClientEvents holds events a persistent projection appended without
// fanning out, so subscribers see only the attempt whose snapshot committed.
type stagedClientEvents struct {
	events []ClientStreamEvent
}

func (staged *stagedClientEvents) saveContext(ctx context.Context) context.Context {
	return ctx
}

type stagedClientEventsKey struct{}

func withStagedClientEvents(ctx context.Context) (context.Context, *stagedClientEvents) {
	staged := &stagedClientEvents{}
	return context.WithValue(ctx, stagedClientEventsKey{}, staged), staged
}

// beginClientEventStagingLocked stages the events this locked projection
// appends when its context asks for it. The projection holds s.mu throughout,
// so no other caller's event is staged; the returned func ends the staging.
func (s *DevelopmentAIAgentClientStore) beginClientEventStagingLocked(ctx context.Context) func() {
	s.stagedClientEvents, _ = ctx.Value(stagedClientEventsKey{}).(*stagedClientEvents)
	return func() { s.stagedClientEvents = nil }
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

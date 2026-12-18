package riidoaiserver

import (
	"context"
	"net/http"
	"time"
)

// Overflow closes the stream: reconnect/reset recovers rather than dropping a commit.
func (s Server) committedSnapshotLive(ctx context.Context, r *http.Request, state *agentSnapshotSyncState, live <-chan ClientStreamEvent, ticks <-chan time.Time) <-chan ClientStreamEvent {
	out := make(chan ClientStreamEvent, 32)
	go func() {
		defer close(out)
		send := func(event ClientStreamEvent) bool { return enqueueCommittedSnapshotEvent(ctx, out, event) }
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticks:
				if event, err := s.committedSnapshotPulse(ctx, r, state); err != nil || !send(event) {
					return
				}
			case event, ok := <-live:
				if !ok {
					return
				}
				if event.EventType == AgentClientEventWorkStatusChanged || clientStreamEventIsTerminalProgress(event) {
					confirmed, err := s.committedSnapshotPulse(ctx, r, state)
					if err != nil || !send(confirmed) {
						return
					}
					continue
				}
				// Status is authoritative only after commit. Low-latency progress remains
				// a preview; confirmed states/membership/presence come from sync cursors.
				if event.EventType == AgentClientEventContextRead {
					if !send(event) {
						return
					}
				} else if event.EventType == AgentClientEventThreadProgress && !clientStreamEventIsTerminalProgress(event) {
					if !send(event) {
						return
					}
				}
			}
		}
	}()
	return out
}

func enqueueCommittedSnapshotEvent(ctx context.Context, out chan<- ClientStreamEvent, event ClientStreamEvent) bool {
	select {
	case out <- event:
		return true
	case <-ctx.Done():
		return false
	default:
		return false
	}
}

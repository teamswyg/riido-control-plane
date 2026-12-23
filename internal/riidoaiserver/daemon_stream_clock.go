package riidoaiserver

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const (
	daemonAssignmentEventsSchema      = "riido-daemon-assignment-events.v1"
	daemonAssignmentReconcileInterval = 5 * time.Second
)

type daemonAssignmentEvent struct {
	SchemaVersion           string                `json:"schema_version"`
	Bindings                []AgentRuntimeBinding `json:"bindings"`
	ConnectionRevision      string                `json:"connection_revision,omitempty"`
	ConnectedPrincipalCount int                   `json:"connected_principal_count,omitempty"`
	AgentIDs                []string              `json:"agent_ids"`
}

type daemonStreamClock struct {
	reconcile, keepalive   *time.Ticker
	lastSnapshot, lastWake time.Time
}

func newDaemonStreamClock() *daemonStreamClock {
	return &daemonStreamClock{lastSnapshot: time.Now(), reconcile: time.NewTicker(daemonAssignmentReconcileInterval), keepalive: time.NewTicker(sseKeepaliveInterval)}
}
func (c *daemonStreamClock) close() { c.reconcile.Stop(); c.keepalive.Stop() }
func (c *daemonStreamClock) wait(ctx context.Context, w http.ResponseWriter, wake <-chan struct{}, quiet func() bool) bool {
	for {
		select {
		case <-ctx.Done():
			return false
		case <-c.keepalive.C:
			if _, err := fmt.Fprint(w, ": keepalive\n\n"); err != nil {
				return false
			}
			if err := http.NewResponseController(w).Flush(); err != nil {
				return false
			}
			continue
		case <-wake:
		case <-c.reconcile.C:
			if quiet() {
				continue
			}
		}
		// A streaming run can commit many events. Coalesce related wakeups so
		// one device never rereads all bindings/queues for each output token.
		if delay := time.Until(c.lastWake.Add(time.Second)); delay > 0 {
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return false
			case <-timer.C:
			}
		}
		select {
		case <-wake:
		default:
		}
		c.lastSnapshot = time.Now()
		c.lastWake = c.lastSnapshot
		return true
	}
}

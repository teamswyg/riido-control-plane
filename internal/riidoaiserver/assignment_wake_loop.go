package riidoaiserver

import (
	"context"
	"time"
)

// One worker per shared hub, even for quiet Store copies. There is no I/O
// when the last listener leaves. Local signals do not wait for this reader.
func (h *assignmentChangeHub) follow(done <-chan struct{}, native *DynamoDBAssignmentOperationStore, devices *DynamoDBAIAgentClientSnapshot) {
	var cached AWSCredentials
	var previous map[string]string
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
		}
		h.mu.Lock()
		active := len(h.subscribers) > 0
		check := h.listeners > 0 && time.Since(h.checkedAt) >= 2500*time.Millisecond
		h.mu.Unlock()
		if check {
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			version := devices.bindingRevision(ctx)
			cancel()
			h.mu.Lock()
			h.revision, h.checkedAt = version, time.Now()
			h.mu.Unlock()
		}
		if !active {
			previous = nil
			h.healthyAt.Store(0)
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 900*time.Millisecond)
		hints, err := native.recentAssignmentHints(ctx, &cached, native.now().Add(-3*time.Second))
		cancel()
		if err != nil {
			h.healthyAt.Store(0)
		} else {
			h.healthyAt.Store(time.Now().UnixMilli())
		}
		h.signalNewHints(previous, hints)
		previous = hints
	}
}

func (h *assignmentChangeHub) signalNewHints(previous, next map[string]string) {
	for key, id := range next {
		if previous[key] != id {
			h.signal(id)
		}
	}
}

func (h *assignmentChangeHub) quiet(versions map[string]string, previous string, last time.Time) bool {
	if previous == "" || previous != h.bindingVersion() || time.Since(last) >= sseKeepaliveInterval-time.Second {
		return false
	}
	if len(versions) > 0 && time.Since(time.UnixMilli(h.healthyAt.Load())) > 2500*time.Millisecond {
		return false
	}
	for _, value := range versions {
		if value != "" {
			return false
		}
	}
	return true
}

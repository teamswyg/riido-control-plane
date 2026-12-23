package riidoaiserver

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"time"
)

func (s Server) handleDaemonAssignmentEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeMethodNotAllowed(w)
		return
	}
	signals, ok := s.assignment.(AssignmentNotificationStore)
	if !ok || s.daemonRuntime == nil || s.devices == nil {
		writeError(w, http.StatusServiceUnavailable, "assignment notifications unavailable")
		return
	}
	deviceID := strings.TrimSpace(r.Header.Get(deviceIDHeader))
	secret := strings.TrimSpace(r.Header.Get(deviceSecretHeader))
	if deviceID == "" || secret == "" {
		writeUnauthorized(w)
		return
	}
	if _, ok := s.authorizeRequest(w, r, AuthorizationRequest{Resource: AuthorizationResourceAgent, Action: AuthorizationActionRead, DeviceID: deviceID}); !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	current, err := s.daemonAssignmentBindings(ctx, deviceID, secret)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "assignment notification snapshot unavailable")
		return
	}
	wake, release, err := signals.WatchAssignmentChanges(ctx, current.AgentIDs)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "assignment notifications unavailable")
		return
	}
	defer func() { release() }()
	subscribed := append([]string(nil), current.AgentIDs...)
	// Snapshot after subscription closes the read/subscribe race.
	hub := s.streamHub(signals)
	revision := hub.bindingVersion()
	current, versions, err := s.daemonAssignmentSnapshot(ctx, deviceID, secret, signals)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "assignment notification snapshot unavailable")
		return
	}
	if s.presenceStore() != nil {
		w.Header().Set("X-Riido-Runtime-Presence", "v1")
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	if err := writeDaemonAssignmentEvent(w, current); err != nil {
		return
	}
	clock := newDaemonStreamClock()
	defer clock.close()
	for clock.wait(ctx, w, wake, func() bool { return hub.quiet(versions, revision, clock.lastSnapshot) }) {
		revision = hub.bindingVersion()
		next, nextVersions, err := s.daemonAssignmentSnapshot(ctx, deviceID, secret, signals)
		if err != nil {
			return
		} // Reconnect reauthenticates; never continue with stale access.
		// A device with no agents still checks for new bindings. Its nil
		// subscription and empty result are the same set.
		if !slices.Equal(subscribed, next.AgentIDs) {
			newWake, newRelease, err := signals.WatchAssignmentChanges(ctx, next.AgentIDs)
			if err != nil {
				return
			}
			release()
			wake, release = newWake, newRelease
			subscribed = append([]string(nil), next.AgentIDs...)
			next, nextVersions, err = s.daemonAssignmentSnapshot(ctx, deviceID, secret, signals)
			if err != nil {
				return
			}
		}
		next.AgentIDs = changedDaemonAssignmentAgents(current, next, versions, nextVersions)
		if len(next.AgentIDs) > 0 || !reflect.DeepEqual(current.Bindings, next.Bindings) || current.ConnectionRevision != next.ConnectionRevision {
			if err := writeDaemonAssignmentEvent(w, next); err != nil {
				return
			}
		}
		current, versions = next, nextVersions
	}
}

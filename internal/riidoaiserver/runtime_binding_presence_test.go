package riidoaiserver

import (
	"testing"
	"time"
)

func TestRuntimeBindingPresenceOnlyMergesOwnedDevice(t *testing.T) {
	f := newRuntimePresenceScenario(t)
	if _, err := f.writer.SyncAIAgentDaemonRuntimeSnapshot(t.Context(), f.principal, f.request); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		id, owner string
		fresh     bool
	}{
		{f.deviceID, f.principal.PrincipalID, true},
		{"unrelated", f.principal.PrincipalID, false},
		{f.deviceID, "unrelated", false},
		{"", f.principal.PrincipalID, true},
	} {
		v := NewDevelopmentAIAgentClientStore()
		if err := v.restoreSnapshot(f.snapshot); err != nil {
			t.Fatal(err)
		}
		p := f.principal
		p.PrincipalID = test.owner
		now := time.Now().UTC()
		f.native.mergeSelectedPresence(t.Context(), v, p, now, test.id)
		device, ok := v.deviceByIDLocked(f.deviceID)
		if !ok || (now.Sub(device.DaemonLastSeenAt) < runtimePresenceFreshness) != test.fresh {
			t.Fatalf("incorrect liveness for %+v", test)
		}
	}
}

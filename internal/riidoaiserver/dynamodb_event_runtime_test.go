package riidoaiserver

import (
	"encoding/json"
	"reflect"
	"testing"
)

// A bounded replay window can still exceed the item budget even if there are
// no saved task threads. Use deterministic, non-user data for that case.
func replayWindowFixture(t *testing.T, count int) AIAgentClientSnapshot {
	t.Helper()
	s := snapshotTestRecord(fixedSnapshotTestNow())
	s.Version = 1
	for i, m := range conversationSnapshotForTest(count).TaskThreadMessages["thread"] {
		raw, err := json.Marshal(map[string]string{"sample": m.Body})
		if err != nil {
			t.Fatal(err)
		}
		s.Events = append(s.Events, AIAgentClientEventSnapshot{Seq: int64(i + 1), EventType: "sample", Payload: raw})
	}
	return s
}

func TestLargeReplayWindowSurvivesRuntimeSync(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	want := replayWindowFixture(t, 180)
	if err := f.store.SaveAIAgentClientSnapshot(t.Context(), want); err != nil {
		t.Fatal(err)
	}
	store, err := OpenPersistentAIAgentClientStore(t.Context(), nil, f.store)
	if err != nil {
		t.Fatal(err)
	}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}
	_, err = store.SyncAIAgentDaemonRuntimeSnapshot(t.Context(), principal, DeviceRuntimeSnapshotSyncRequest{
		DeviceID: "device-a", DaemonID: "daemon-replay", Runtimes: []RuntimeSnapshotRecord{{RuntimeID: "daemon-replay:codex", Kind: RuntimeKindCodex}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := f.store.LoadAIAgentClientSnapshot(t.Context())
	if err != nil || !ok {
		t.Fatalf("reload: found=%t err=%v", ok, err)
	}
	if len(got.Events) < len(want.Events) || !reflect.DeepEqual(got.Events[:len(want.Events)], want.Events) {
		t.Fatal("replay events changed or dropped")
	}
	if len(got.Daemons) != 1 || got.Daemons[0].DaemonID != "daemon-replay" {
		t.Fatal("runtime not saved")
	}
}

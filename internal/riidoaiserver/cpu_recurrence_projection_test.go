package riidoaiserver

import (
	"fmt"
	"testing"
	"time"
)

// Exercise the production event -> client projection -> native Dynamo HTTP
// save path; one active task must not re-encode unrelated completed history.
func TestCPURecurrenceProjectionWorkBudget(t *testing.T) {
	var allocated [2]int64
	for i, tasks := range []int{1, 2400} {
		t.Run(fmt.Sprint(tasks), func(t *testing.T) {
			fixture := newMembershipSharedDynamoFixture(t)
			snapshot, _ := syncHistoryFixture(tasks)
			if tasks > 1 {
				for j := range tasks {
					key := fmt.Sprintf("thread-%d", j)
					if j >= 1500 {
						snapshot.TaskThreads[key] = nil
					} else {
						snapshot.TaskThreads[key][0].Lines = snapshot.TaskThreads[key][0].Lines[:24]
					}
				}
			}
			snapshot.Version = 1
			snapshot.TaskThreads["thread-0"][0].AssignmentState = AgentAssignmentStateRunning
			for _, threads := range snapshot.TaskThreads {
				for j := range threads {
					threads[j].AgentSnapshot = &AIAgentTaskThreadAgentSnapshot{AgentID: "agent-a", CapturedAt: time.Unix(100, 0).UTC()}
				}
			}
			items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, item := range items {
				fixture.items[membershipDynamoKey(item)] = item
			}
			db := newSnapshotDynamoDBStore(t, time.Now().UTC(), fixture.server.URL, nil)
			t.Cleanup(func() { _ = db.Close() })
			loaded, found, err := db.LoadAIAgentClientSnapshot(t.Context())
			if err != nil || !found {
				t.Fatal("load", found, err)
			}
			base := NewDevelopmentAIAgentClientStore()
			if err := base.restoreSnapshot(loaded); err != nil {
				t.Fatal(err)
			}
			client := &PersistentAIAgentClientStore{
				DevelopmentAIAgentClientStore: base,
				snapshotStore:                 db, version: loaded.Version, snapshotReloadInterval: time.Hour,
				snapshotLastReloadAt: time.Now().UTC(),
			}
			seq := 0
			progress := func() error {
				seq++
				event := TaskEvent{
					TaskID: "thread-0", AssignmentID: "thread-0", AgentID: "agent-a",
					State: AssignmentRunning, Type: EventProviderLog, Message: fmt.Sprintf("progress %d", seq), At: time.Now().UTC(),
				}
				return client.RecordAIAgentAssignmentEvent(t.Context(), event.AgentID, AgentEventRequest{}, event)
			}
			if err := progress(); err != nil { // Warm immutable caches before measuring.
				t.Fatal(err)
			}
			result := testing.Benchmark(func(b *testing.B) {
				b.Helper()
				b.ReportAllocs()
				for range b.N {
					if err := progress(); err != nil {
						b.Fatal(err)
					}
				}
			})
			allocated[i] = result.AllocedBytesPerOp()
			t.Logf("tasks=%d %s %s", tasks, result.String(), result.MemString())
		})
	}
	// Keep codec scratch and retained-history work independently bounded.
	// Reducing the small case must not change the retained case's allowance;
	// increasing it must not conceal a regression in that case either.
	if allocated[0] > 1<<20 || allocated[1] > 10<<20 {
		t.Fatalf("projection allocation budget exceeded: one=%dB retained-history=%dB", allocated[0], allocated[1])
	}
}

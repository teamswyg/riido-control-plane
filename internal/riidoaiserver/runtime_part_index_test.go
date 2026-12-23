package riidoaiserver

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/teamswyg/riido-contracts/assignment"
)

func TestRuntimePartIndexIsolationAndInvalidation(t *testing.T) {
	var idx runtimePartIndex
	if idx.slot(dynamoDBAIAgentClientSnapshotPartDeviceCredentials) != nil || idx.slot(dynamoDBAIAgentClientSnapshotPartDeviceConnections) != nil {
		t.Fatal("credential or permission cache")
	}
	s := snapshotTestRecord(fixedSnapshotTestNow())
	s.Devices[0].ConnectedWorkspaceIDs = []string{"workspace"}
	s.Devices[0].ClientStatus = &DeviceClientStatus{AgentSupported: true}
	s.Devices[0].Runtimes = []RuntimeRecord{{Models: []RuntimeModelRecord{{ReasoningEfforts: []string{"high"}}}}}
	s.Daemons = []DeviceDaemonRecord{{SupportedActions: []DaemonControlAction{"start"}}}
	s.Agents[0].ReferenceFolders = &assignment.ReferenceFolders{Paths: []string{"/tmp/test"}}
	items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	want, err := decodeDeviceHeartbeatSnapshot(current, items)
	if err != nil {
		t.Fatal(err)
	}
	for range 3 {
		got, err := idx.decodeDeviceParts(current, items, deviceHeartbeatSnapshotParts)
		if err != nil || !reflect.DeepEqual(want, got) {
			t.Fatal("shared data mutated", err)
		}
		got.Devices[0].ClientStatus.AgentSupported = false
		got.Devices[0].ConnectedWorkspaceIDs[0] = "other"
		got.Devices[0].Runtimes[0].Models[0].ReasoningEfforts[0] = "low"
		got.Daemons[0].SupportedActions[0] = "changed"
		got.Agents[0].ReferenceFolders.Paths[0] = "changed"
	}
	item := dynamoDBAIAgentClientSnapshotItemsByPart(items)[dynamoDBAIAgentClientSnapshotPartDevices]
	for _, field := range []string{"part_gzip", "part_hash"} {
		orig := item[field]["S"]
		item[field]["S"] = "corrupt"
		if _, err := idx.decodeDeviceParts(current, items, deviceHeartbeatSnapshotParts); err == nil {
			t.Fatal("corrupt field accepted", field)
		}
		if _, _, err := idx.decodeAgentReadProjection(t.Context(), items, agentReadParts(agentReadRuntime), nil); err == nil {
			t.Fatal("corrupt projection accepted", field)
		}
		item[field]["S"] = orig
	}
	s.Devices[0].OwnerPrincipalID = "different"
	s.Agents = nil
	items, _, _, err = encodeSplitDynamoDBAIAgentClientSnapshot(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, _, err := idx.decodeAgentReadProjection(t.Context(), items, agentReadParts(agentReadRuntime), nil)
	if err != nil || got.Devices[0].OwnerPrincipalID != "different" || len(got.Agents) != 0 {
		t.Fatal("outdated projection", err)
	}
}

func BenchmarkRuntimePartDecode(b *testing.B) {
	s := snapshotTestRecord(fixedSnapshotTestNow())
	for i := range 200 {
		id := fmt.Sprint(i)
		d := DeviceRecord{DeviceID: id, OwnerPrincipalID: id}
		for j := range 5 {
			d.Runtimes = append(d.Runtimes, RuntimeRecord{RuntimeID: fmt.Sprint(i, "-", j), DeviceID: id, Models: []RuntimeModelRecord{{ModelID: "test", ReasoningEfforts: []string{"low", "high"}}}})
		}
		s.Devices = append(s.Devices, d)
		s.Daemons = append(s.Daemons, DeviceDaemonRecord{DeviceID: id, DaemonID: id})
		s.Agents = append(s.Agents, AgentClientRecord{AgentID: id, OwnerPrincipalID: id})
	}
	items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(s, nil)
	if err != nil {
		b.Fatal(err)
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	for _, idx := range []*runtimePartIndex{nil, {}} {
		b.Run(fmt.Sprintf("reuse=%t", idx != nil), func(b *testing.B) {
			for b.Loop() {
				got, err := idx.decodeDeviceParts(current, items, deviceHeartbeatSnapshotParts)
				if err != nil || len(got.Devices) != len(s.Devices) {
					b.Fatal("decode", err)
				}
			}
		})
	}
}

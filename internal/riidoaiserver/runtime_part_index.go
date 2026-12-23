package riidoaiserver

import (
	"slices"
	"sync/atomic"
)

// Keep one immutable decoding per inline part. Every request must still
// transact the current manifest and payload. Never reuse credentials,
// connection grants, authorization results or presence decisions.
type runtimePartIndex struct {
	devices, daemons, agents atomic.Pointer[runtimePartEntry]
}
type runtimePartEntry struct {
	hash, compressed string
	devices          []DeviceRecord
	daemons          []DeviceDaemonRecord
	agents           []AgentClientRecord
}

func (idx *runtimePartIndex) slot(name string) *atomic.Pointer[runtimePartEntry] {
	if idx == nil {
		return nil
	}
	switch name {
	case dynamoDBAIAgentClientSnapshotPartDevices:
		return &idx.devices
	case dynamoDBAIAgentClientSnapshotPartDaemons:
		return &idx.daemons
	case dynamoDBAIAgentClientSnapshotPartAgents:
		return &idx.agents
	}
	return nil
}

func (idx *runtimePartIndex) read(name, expected string, item map[string]map[string]string, out *AIAgentClientSnapshot) (bool, error) {
	slot := idx.slot(name)
	if slot == nil || expected == "" || dynamoDBStringValue(item, "chunk_hashes_json") != "" {
		return false, nil
	}
	if expected != dynamoDBStringValue(item, "part_hash") {
		return true, errAIAgentSnapshotConflict
	}
	compressed := dynamoDBStringValue(item, "part_gzip")
	entry := slot.Load()
	if entry == nil || entry.hash != expected || entry.compressed != compressed {
		raw, err := snapshotPartRaw(item, nil)
		if err != nil || sha256Hex(raw) != expected {
			return true, errAIAgentSnapshotConflict
		}
		var decoded AIAgentClientSnapshot
		if err := unmarshalDynamoDBAIAgentClientSnapshotPart(name, raw, &decoded); err != nil {
			return true, err
		}
		entry = &runtimePartEntry{hash: expected, compressed: compressed, devices: decoded.Devices, daemons: decoded.Daemons, agents: decoded.Agents}
		slot.Store(entry)
	}
	entry.copyInto(name, out)
	return true, nil
}

// Preserve nil versus empty slices and isolate even nested model options.
func (entry *runtimePartEntry) copyInto(name string, out *AIAgentClientSnapshot) {
	switch name {
	case dynamoDBAIAgentClientSnapshotPartAgents:
		out.Agents = slices.Clone(entry.agents)
		for i, a := range out.Agents {
			if a.ReferenceFolders != nil {
				folders := *a.ReferenceFolders
				folders.Paths = slices.Clone(folders.Paths)
				out.Agents[i].ReferenceFolders = &folders
			}
		}
	case dynamoDBAIAgentClientSnapshotPartDaemons:
		out.Daemons = slices.Clone(entry.daemons)
		for i, d := range out.Daemons {
			out.Daemons[i].SupportedActions = slices.Clone(d.SupportedActions)
		}
	case dynamoDBAIAgentClientSnapshotPartDevices:
		out.Devices = slices.Clone(entry.devices)
		for i := range out.Devices {
			d := &out.Devices[i]
			d.ConnectedWorkspaceIDs = slices.Clone(d.ConnectedWorkspaceIDs)
			if d.ClientStatus != nil {
				v := *d.ClientStatus
				d.ClientStatus = &v
			}
			d.Runtimes = slices.Clone(d.Runtimes)
			for j := range d.Runtimes {
				r := &d.Runtimes[j]
				r.Models = slices.Clone(r.Models)
				for k, m := range r.Models {
					r.Models[k].ReasoningEfforts = slices.Clone(m.ReasoningEfforts)
				}
			}
		}
	}
}

package riidoaiserver

import (
	"reflect"
	"testing"
)

func TestUnchangedSnapshotPartSkipsCompression(t *testing.T) {
	s := chunkedThreadSnapshotForTest(t)
	_, hashes, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	parts, err := encodeDynamoDBAIAgentClientSnapshotParts(s, hashes)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range parts {
		if part.hash != hashes[part.name] || (part.gzip != "") != (part.name == dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships) {
			t.Fatal(part.name)
		}
	}
	s.TaskThreads["task"][0].Message += "x"
	changed, err := encodeDynamoDBAIAgentClientSnapshotParts(s, hashes)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range changed {
		if part.name != dynamoDBAIAgentClientSnapshotPartTaskThreads {
			continue
		}
		full, err := encodeDynamoDBAIAgentClientSnapshotPart(part.name, s.TaskThreads)
		if err != nil || part.hash == hashes[part.name] || !reflect.DeepEqual(part, full) {
			t.Fatal("changed thread was not encoded identically", err)
		}
		return
	}
	t.Fatal("missing thread")
}

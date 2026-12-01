package riidoaiserver

import "testing"

func TestDynamoDBDeviceHeartbeatRejectsIncompleteOrCorruptAuthority(t *testing.T) {
	for _, kind := range []string{"missing part", "wrong envelope", "wrong manifest", "wrong payload", "wrong part hash"} {
		t.Run(kind, func(t *testing.T) {
			snapshot, _, _ := deviceHeartbeatTestSnapshot(t)
			items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, nil)
			if err != nil {
				t.Fatal(err)
			}
			current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
			part := dynamoDBAIAgentClientSnapshotItemsByPart(items)[dynamoDBAIAgentClientSnapshotPartDeviceCredentials]
			switch kind {
			case "missing part":
				delete(part, "part_name")
			case "wrong envelope":
				part["pk"]["S"] = "unrelated-partition"
			case "wrong manifest":
				current["part_hashes_json"]["S"] = "{}"
			case "wrong payload":
				part["part_gzip"]["S"] = "corrupt"
			case "wrong part hash":
				part["part_hash"]["S"] = "wrong"
			}
			if _, err := decodeDeviceHeartbeatSnapshot(current, items); err == nil {
				t.Fatal("corrupt authorization snapshot was accepted")
			}
		})
	}
}

func TestDynamoDBDeviceHeartbeatMissingSnapshotFailsClosed(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	_, found, err := f.store.loadDeviceHeartbeatSnapshot(t.Context())
	if err != nil || found {
		t.Fatalf("missing snapshot found=%v err=%v", found, err)
	}
}

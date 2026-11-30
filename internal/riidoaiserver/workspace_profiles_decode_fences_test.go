package riidoaiserver

import (
	"encoding/json"
	"testing"
)

func TestWorkspaceProfilesRejectInvalidCommittedParts(t *testing.T) {
	for _, name := range workspaceProfilesPartNames {
		for _, failure := range []string{"missing", "payload", "hash"} {
			t.Run(name+"/"+failure, func(t *testing.T) {
				snapshot := workspaceProfilesParitySnapshot(fixedSnapshotTestNow(), "explicit")
				items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, nil)
				if err != nil {
					t.Fatal(err)
				}
				current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
				item := dynamoDBAIAgentClientSnapshotItemsByPart(items)[name]
				switch failure {
				case "missing":
					filtered := items[:0]
					for _, candidate := range items {
						if dynamoDBStringValue(candidate, "part_name") != name {
							filtered = append(filtered, candidate)
						}
					}
					items = filtered
				case "payload":
					item["part_gzip"] = map[string]string{"S": "invalid"}
				case "hash":
					var hashes map[string]string
					if err := json.Unmarshal([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
						t.Fatal(err)
					}
					hashes[name] = "wrong"
					raw, _ := json.Marshal(hashes)
					current["part_hashes_json"] = map[string]string{"S": string(raw)}
				}
				if _, err := decodeWorkspaceProfilesSnapshot(current, items); err == nil {
					t.Fatal("invalid committed projection accepted")
				}
			})
		}
	}
}

func TestWorkspaceProfilesIgnoreUnadvertisedMembership(t *testing.T) {
	snapshot := workspaceProfilesParitySnapshot(fixedSnapshotTestNow(), "explicit")
	items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, nil)
	if err != nil {
		t.Fatal(err)
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	var hashes map[string]string
	if err := json.Unmarshal([]byte(dynamoDBStringValue(current, "part_hashes_json")), &hashes); err != nil {
		t.Fatal(err)
	}
	delete(hashes, dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships)
	raw, _ := json.Marshal(hashes)
	current["part_hashes_json"] = map[string]string{"S": string(raw)}
	item := dynamoDBAIAgentClientSnapshotItemsByPart(items)[dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships]
	item["part_gzip"] = map[string]string{"S": "orphan-invalid"}
	got, err := decodeWorkspaceProfilesSnapshot(current, items)
	if err != nil || got.TaskAgentMemberships != nil {
		t.Fatalf("uncommitted membership applied: %v", err)
	}
}

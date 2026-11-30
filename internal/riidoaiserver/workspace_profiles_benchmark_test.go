package riidoaiserver

import (
	"fmt"
	"strings"
	"testing"
)

func BenchmarkWorkspaceProfilesSnapshotRestore(b *testing.B) {
	snapshot := workspaceProfilesParitySnapshot(fixedSnapshotTestNow(), "explicit")
	snapshot.TaskThreadMessages = map[string][]AIAgentTaskThreadHistoryMessage{"unrelated": {}}
	for i := range 2000 {
		snapshot.TaskThreadMessages["unrelated"] = append(snapshot.TaskThreadMessages["unrelated"], AIAgentTaskThreadHistoryMessage{MessageID: fmt.Sprint(i), Body: strings.Repeat("unrelated conversation text ", 100)})
	}
	items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshot, nil)
	if err != nil {
		b.Fatal(err)
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	selected := []map[string]map[string]string{current}
	byPart := dynamoDBAIAgentClientSnapshotItemsByPart(items)
	for _, name := range workspaceProfilesPartNames {
		selected = append(selected, byPart[name])
	}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: "workspace-dev"}
	for _, mode := range []string{"full", "profiles"} {
		b.Run(mode, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var value AIAgentClientSnapshot
				if mode == "full" {
					value, _, err = decodeSplitDynamoDBAIAgentClientSnapshot(items)
				} else {
					var projection workspaceProfilesSnapshot
					projection, err = decodeWorkspaceProfilesSnapshot(current, selected)
					value = AIAgentClientSnapshot{SchemaVersion: projection.SchemaVersion, WorkspaceID: projection.WorkspaceID, Agents: projection.Agents, TaskThreads: projection.TaskThreads, TaskAgentMemberships: projection.TaskAgentMemberships}
				}
				if err != nil {
					b.Fatal(err)
				}
				model := NewDevelopmentAIAgentClientStore()
				if err := model.restoreSnapshot(value); err != nil {
					b.Fatal(err)
				}
				model.repairStaleActiveTaskThreads(fixedSnapshotTestNow())
				if _, err := model.ListWorkspaceAssignedAgentProfiles(b.Context(), principal); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

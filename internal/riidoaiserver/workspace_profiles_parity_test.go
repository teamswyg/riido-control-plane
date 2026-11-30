package riidoaiserver

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestWorkspaceProfilesMatchFullRestore(t *testing.T) {
	now := fixedSnapshotTestNow()
	principals := []AuthorizationResult{
		{PrincipalID: "user-1", WorkspaceID: "workspace-dev"},
		{PrincipalID: "other", WorkspaceID: "workspace-dev"},
		{PrincipalID: "admin", WorkspaceID: "workspace-dev", Roles: []AgentCatalogRole{AgentCatalogRoleAdmin}},
		{PrincipalID: "user-1", WorkspaceID: "elsewhere"},
		{PrincipalID: "user-1"},
	}
	for _, mode := range []string{"legacy", "empty", "explicit"} {
		t.Run(mode, func(t *testing.T) {
			snapshot := workspaceProfilesParitySnapshot(now, mode)
			f := newSnapshotDynamoDBFixture(t, now, nil, nil)
			defer f.close()
			if err := f.store.SaveAIAgentClientSnapshot(t.Context(), snapshot); err != nil {
				t.Fatal(err)
			}
			for len(f.requests) > 0 {
				<-f.requests
			}
			store := &PersistentAIAgentClientStore{DevelopmentAIAgentClientStore: NewDevelopmentAIAgentClientStore(), snapshotStore: f.store, snapshotClock: func() time.Time { return now }}
			full := NewDevelopmentAIAgentClientStore()
			if err := full.restoreSnapshot(snapshot); err != nil {
				t.Fatal(err)
			}
			full.repairStaleActiveTaskThreads(now)
			for _, principal := range principals {
				want, err := full.ListWorkspaceAssignedAgentProfiles(t.Context(), principal)
				if err != nil {
					t.Fatal(err)
				}
				got, err := store.ListWorkspaceAssignedAgentProfiles(t.Context(), principal)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("profile parity changed for %s/%s", principal.PrincipalID, principal.WorkspaceID)
				}
				request := <-f.requests
				if request.header.Get("X-Amz-Target") != dynamoDBSnapshotTransactGetTarget {
					t.Fatal("profile read queried full snapshot")
				}
				var payload struct {
					TransactItems []struct {
						Get struct{ Key map[string]map[string]string }
					}
				}
				if err := json.Unmarshal(request.body, &payload); err != nil {
					t.Fatal(err)
				}
				keys := []string{}
				for _, item := range payload.TransactItems {
					keys = append(keys, dynamoDBStringValue(item.Get.Key, "sk"))
				}
				wantKeys := []string{dynamoDBAIAgentClientSnapshotSK}
				for _, name := range workspaceProfilesPartNames {
					wantKeys = append(wantKeys, dynamoDBAIAgentClientSnapshotPartSK(name))
				}
				if !reflect.DeepEqual(keys, wantKeys) || len(f.requests) != 0 {
					t.Fatalf("unexpected profile data read: %v", keys)
				}
			}
		})
	}
}

package riidoaiserver

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestWorkspaceProfilesLegacyAndMissingUseFallback(t *testing.T) {
	now := fixedSnapshotTestNow()
	for _, legacy := range []bool{false, true} {
		f := newSnapshotDynamoDBFixture(t, now, nil, nil)
		if legacy {
			raw, err := json.Marshal(snapshotTestRecord(now))
			if err != nil {
				t.Fatal(err)
			}
			f.items[dynamoDBAIAgentClientSnapshotSK] = map[string]map[string]string{"pk": {"S": dynamoDBAIAgentClientSnapshotPK}, "sk": {"S": dynamoDBAIAgentClientSnapshotSK}, "snapshot_json": {"S": string(raw)}}
		}
		_, found, err := f.store.loadWorkspaceProfilesSnapshot(t.Context())
		f.close()
		if err != nil || found {
			t.Fatalf("legacy=%v unexpectedly handled: %v", legacy, err)
		}
	}
	snapshots := &memoryAIAgentClientSnapshotStore{}
	store, err := OpenPersistentAIAgentClientStore(t.Context(), NewDevelopmentAIAgentClientStore(), snapshots)
	if err != nil {
		t.Fatal(err)
	}
	principal := AuthorizationResult{PrincipalID: "user-1", WorkspaceID: defaultAIAgentClientWorkspaceID}
	if _, err := store.ListWorkspaceAssignedAgentProfiles(t.Context(), principal); err != nil {
		t.Fatal(err)
	}
}

func TestWorkspaceProfilesHonorClosedAndCancelled(t *testing.T) {
	f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
	defer f.close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := f.store.loadWorkspaceProfilesSnapshot(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation lost: %v", err)
	}
	if len(f.requests) != 0 {
		t.Fatal("cancelled read issued network request")
	}
	if err := f.store.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.store.loadWorkspaceProfilesSnapshot(t.Context()); err == nil {
		t.Fatal("closed snapshot read accepted")
	}
}

func TestWorkspaceProfilesRejectManifestAndSchemaErrors(t *testing.T) {
	for _, field := range []string{"storage_version", "schema_version", "part_hashes_json"} {
		t.Run(field, func(t *testing.T) {
			items, _, _, err := encodeSplitDynamoDBAIAgentClientSnapshot(snapshotTestRecord(time.Now()), nil)
			if err != nil {
				t.Fatal(err)
			}
			current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
			current[field] = map[string]string{"S": "invalid"}
			if _, err := decodeWorkspaceProfilesSnapshot(current, items); err == nil {
				t.Fatal("malformed projection accepted")
			}
		})
	}
}

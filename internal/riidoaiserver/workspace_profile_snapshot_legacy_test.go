package riidoaiserver

import (
	"context"
	"encoding/json"
	"testing"
)

func TestReadOnlyProfileSnapshotLeavesLegacyMigrationToLockedPath(t *testing.T) {
	now := fixedSnapshotTestNow()
	payload, err := json.Marshal(snapshotTestRecord(now))
	if err != nil {
		t.Fatal(err)
	}
	items := map[string]map[string]map[string]string{
		dynamoDBAIAgentClientSnapshotSK: {
			"pk":             {"S": dynamoDBAIAgentClientSnapshotPK},
			"sk":             {"S": dynamoDBAIAgentClientSnapshotSK},
			"schema_version": {"S": AIAgentClientPersistenceSchemaVersion},
			"snapshot_json":  {"S": string(payload)},
		},
	}
	fixture := newSnapshotDynamoDBFixture(t, now, items, nil)
	defer fixture.close()
	creds, err := fixture.store.desktopPresenceCredentials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(t.Context(), taskAgentFreshSnapshotContextKey{}, true)
	if _, found, err := fixture.store.loadSnapshot(ctx, creds, false); found || err != nil {
		t.Fatalf("read-only legacy fallback: found=%v err=%v", found, err)
	}
	assertProfileSnapshotOnlyReads(t, fixture)
}

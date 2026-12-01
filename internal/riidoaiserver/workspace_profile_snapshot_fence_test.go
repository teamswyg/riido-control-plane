package riidoaiserver

import (
	"context"
	"maps"
	"reflect"
	"testing"
)

func TestReadOnlyProfileSnapshotDoesNotReplaceActorFences(t *testing.T) {
	now := fixedSnapshotTestNow()
	fixture := newSnapshotDynamoDBFixture(t, now, nil, nil)
	defer fixture.close()
	first := snapshotTestRecord(now)
	first.Version = 1
	if err := fixture.store.SaveAIAgentClientSnapshot(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	actorHashes := maps.Clone(fixture.store.partHashes)
	actorOnboarding := fixture.store.onboardingBaseline

	peer := newSnapshotDynamoDBStore(t, now, fixture.server.URL, nil)
	defer peer.Close()
	second := snapshotTestRecord(now)
	second.Version, second.ExpectedVersion = 2, 1
	second.Agents[0].Name = "New committed profile"
	if err := peer.SaveAIAgentClientSnapshot(t.Context(), second); err != nil {
		t.Fatal(err)
	}
	for len(fixture.requests) > 0 {
		<-fixture.requests
	}

	creds, err := fixture.store.desktopPresenceCredentials(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(t.Context(), taskAgentFreshSnapshotContextKey{}, true)
	got, found, err := fixture.store.loadSnapshot(ctx, creds, false)
	if err != nil || !found || got.Version != 2 || got.Agents[0].Name != second.Agents[0].Name {
		t.Fatalf("read-only fresh load: found=%v version=%d err=%v", found, got.Version, err)
	}
	if !maps.Equal(actorHashes, fixture.store.partHashes) || !reflect.DeepEqual(actorOnboarding, fixture.store.onboardingBaseline) {
		t.Fatal("read-only load replaced the actor's write baseline")
	}
	assertProfileSnapshotOnlyReads(t, fixture)
}

func assertProfileSnapshotOnlyReads(t *testing.T, fixture *snapshotDynamoDBFixture) {
	t.Helper()
	if len(fixture.requests) == 0 {
		t.Fatal("probe did not exercise native DynamoDB")
	}
	for len(fixture.requests) > 0 {
		target := (<-fixture.requests).header.Get("X-Amz-Target")
		if target != dynamoDBSnapshotTransactGetTarget && target != dynamoDBQueryTarget {
			t.Fatalf("detached read issued unexpected DynamoDB operation %s", target)
		}
	}
}

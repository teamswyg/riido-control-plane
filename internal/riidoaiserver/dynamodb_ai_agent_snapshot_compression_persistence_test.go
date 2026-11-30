package riidoaiserver

import (
	"context"
	"strconv"
	"testing"
)

func TestSnapshotCompressionCacheNormalAndOwnedSaves(t *testing.T) {
	for _, preserve := range []bool{false, true} {
		t.Run(strconv.FormatBool(preserve), func(t *testing.T) {
			f := newSnapshotDynamoDBFixture(t, fixedSnapshotTestNow(), nil, nil)
			defer f.close()
			ctx := context.WithValue(t.Context(), taskAgentPreserveMembershipContextKey{}, preserve)
			snapshot := conversationSnapshotForTest(200)
			if err := f.store.SaveAIAgentClientSnapshot(ctx, snapshot); err != nil {
				t.Fatal(err)
			}
			snapshot.ExpectedVersion = 1
			snapshot.Version = 2
			if err := f.store.SaveAIAgentClientSnapshot(ctx, snapshot); err != nil {
				t.Fatal(err)
			}
			if f.store.compressionCache.bytes == 0 {
				t.Fatal("actual storage path did not retain compressed parts")
			}
			snapshot.TaskThreadMessages["thread"][0].Body += " updated"
			snapshot.ExpectedVersion = 2
			snapshot.Version = 3
			if err := f.store.SaveAIAgentClientSnapshot(ctx, snapshot); err != nil {
				t.Fatal(err)
			}
			loaded, found, err := f.store.LoadAIAgentClientSnapshot(ctx)
			if err != nil || !found {
				t.Fatalf("reload: found=%v err=%v", found, err)
			}
			if loaded.TaskThreadMessages["thread"][0].Body != snapshot.TaskThreadMessages["thread"][0].Body {
				t.Fatal("changed content reused an old compressed part")
			}
		})
	}
}

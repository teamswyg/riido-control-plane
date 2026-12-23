package riidoaiserver

import (
	"context"
	"time"
)

func (s *DynamoDBAIAgentClientSnapshot) load(ctx context.Context, credentials AWSCredentials) (snapshot AIAgentClientSnapshot, ok bool, err error) {
	startedAt := time.Now()
	var snapshotBytes int64
	defer func() {
		s.observeAIAgentClientSnapshot(AIAgentClientSnapshotLoad, startedAt, snapshotBytes, err)
	}()
	itemsStarted := time.Now()
	items, isAtomic, err := s.loadSnapshotItems(ctx, credentials)
	recordWorkspaceProfileSnapshotStage(ctx, "snapshot_items", time.Since(itemsStarted))
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if len(current) == 0 {
		return AIAgentClientSnapshot{}, false, nil
	}
	if dynamoDBAIAgentClientSnapshotItemIsLegacy(current) {
		return s.loadLegacySnapshot(ctx, current, credentials)
	}
	if !isAtomic {
		items, err = s.readMembershipCommit(ctx, items, credentials)
		if err != nil {
			return AIAgentClientSnapshot{}, false, err
		}
	}
	if items, err = withoutUncommittedCommentThreadLinks(items); err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	decodeStarted := time.Now()
	history, _ := ctx.Value(taskReadKey{}).(*taskReadRequest)
	snapshot, snapshotBytes, err = decodeSnapshotWithHistory(items, history)
	recordWorkspaceProfileSnapshotStage(ctx, "snapshot_decode", time.Since(decodeStarted))
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	s.partHashes = dynamoDBAIAgentClientSnapshotPartHashes(items)
	s.observeCommentThreadLinksWrite(s.partHashes, restoresClientCache(ctx))
	s.onboardingBaseline = onboardingOwnedSnapshot(snapshot)
	return snapshot, true, nil
}

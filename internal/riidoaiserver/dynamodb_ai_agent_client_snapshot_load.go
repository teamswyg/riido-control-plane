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
	items, isAtomic, err := s.loadSnapshotItems(ctx, credentials)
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
	snapshot, snapshotBytes, err = decodeSplitDynamoDBAIAgentClientSnapshot(items)
	if err != nil {
		return AIAgentClientSnapshot{}, false, err
	}
	s.partHashes = dynamoDBAIAgentClientSnapshotPartHashes(items)
	s.onboardingBaseline = onboardingOwnedSnapshot(snapshot)
	return snapshot, true, nil
}

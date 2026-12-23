package riidoaiserver

import (
	"context"
	"time"
)

// Roster task rows are immutable until copied by restoreAgentReadSnapshot.
func (s *DynamoDBAIAgentClientSnapshot) loadReadProjection(ctx context.Context, kind aiAgentReadProjection) (snapshot AIAgentClientSnapshot, ok bool, err error) {
	started := time.Now()
	var bytes int64
	defer func() { s.observeAIAgentClientSnapshot(AIAgentClientSnapshotLoad, started, bytes, err) }()
	if err = ctx.Err(); err != nil {
		return snapshot, ok, err
	}
	select {
	case <-s.done:
		err = errDynamoDBAIAgentClientSnapshotClosed()
		return snapshot, ok, err
	default:
	}
	credentials, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return snapshot, false, err
	}
	if task, ok := ctx.Value(taskReadKey{}).(string); ok && (kind == agentReadHistory || kind == agentReadReceiptThread) {
		ctx = context.WithValue(ctx, taskReadKey{}, &taskReadRequest{task: task, index: &s.taskIndex, hits: make(map[string]*taskPartIndex)})
	}
	// A fresh transaction always supplies CURRENT, permissions and descriptors.
	// Only previously verified, immutable conversation parts can be reused.
	if isRosterRead(kind) || kind == agentReadSync {
		ctx = context.WithValue(ctx, taskReadKey{}, &taskReadRequest{full: true, index: &s.projectionIndex, hits: make(map[string]*taskPartIndex)})
	}
	parts := agentReadParts(kind)
	ctx = context.WithValue(ctx, aiAgentReadPartsContextKey{}, parts)
	itemsStarted := time.Now()
	items, err := s.readMembershipCommit(ctx, nil, credentials)
	recordWorkspaceProfileSnapshotStage(ctx, "snapshot_items", time.Since(itemsStarted))
	if err != nil {
		return snapshot, false, err
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if len(current) == 0 {
		return snapshot, false, nil
	}
	if dynamoDBAIAgentClientSnapshotItemIsLegacy(current) {
		// The legacy decoder mutates baselines; use the already-isolated loader.
		return s.loadReadOnlySnapshot(context.WithValue(ctx, aiAgentReadPartsContextKey{}, []string(nil)))
	}
	decodeStarted := time.Now()
	var cache *rosterThreadCache
	if isRosterRead(kind) {
		cache = &s.rosterThreads
	}
	snapshot, bytes, err = s.runtimeIndex.decodeAgentReadProjection(ctx, items, parts, cache)
	recordWorkspaceProfileSnapshotStage(ctx, "snapshot_decode", time.Since(decodeStarted))
	return snapshot, err == nil, err
}

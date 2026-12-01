package riidoaiserver

import "context"

func (s *PersistentAIAgentClientStore) readWorkspaceProfileView(ctx context.Context) (*DevelopmentAIAgentClientStore, error) {
	native, ok := s.snapshotStore.(*DynamoDBAIAgentClientSnapshot)
	if !ok || native == nil {
		return nil, nil
	}
	select {
	case <-native.done:
		return nil, errDynamoDBAIAgentClientSnapshotClosed()
	default:
	}
	creds, err := native.desktopPresenceCredentials(ctx)
	if err != nil {
		return nil, err
	}
	snapshot, found, err := native.loadSnapshot(context.WithValue(ctx, taskAgentFreshSnapshotContextKey{}, true), creds, false)
	if err != nil || !found {
		return nil, err
	}
	now := s.snapshotNow().UTC()
	for _, threads := range snapshot.TaskThreads {
		for _, thread := range threads {
			if staleActiveTaskThread(thread, now) {
				return nil, nil
			}
		}
	}
	model := NewDevelopmentAIAgentClientStore()
	if err := model.restoreSnapshot(snapshot); err != nil {
		return nil, err
	}
	return model, nil
}

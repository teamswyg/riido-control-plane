package riidoaiserver

import "context"

var workspaceProfilesPartNames = []string{
	dynamoDBAIAgentClientSnapshotPartAgents,
	dynamoDBAIAgentClientSnapshotPartTaskThreads,
	dynamoDBAIAgentClientSnapshotPartTaskAgentMemberships,
}

func (s *DynamoDBAIAgentClientSnapshot) loadWorkspaceProfilesSnapshot(ctx context.Context) (workspaceProfilesSnapshot, bool, error) {
	if err := ctx.Err(); err != nil {
		return workspaceProfilesSnapshot{}, false, err
	}
	select {
	case <-s.done:
		return workspaceProfilesSnapshot{}, false, errDynamoDBAIAgentClientSnapshotClosed()
	default:
	}
	credentials, err := s.desktopPresenceCredentials(ctx)
	if err != nil {
		return workspaceProfilesSnapshot{}, false, err
	}
	items, err := s.readWorkspaceProfileItems(ctx, credentials)
	if err != nil {
		return workspaceProfilesSnapshot{}, false, err
	}
	current := dynamoDBAIAgentClientSnapshotCurrentItem(items)
	if len(current) == 0 || dynamoDBAIAgentClientSnapshotItemIsLegacy(current) {
		return workspaceProfilesSnapshot{}, false, nil
	}
	items, err = s.loadConversationChunks(ctx, items, credentials)
	if err != nil {
		return workspaceProfilesSnapshot{}, false, err
	}
	projection, err := decodeWorkspaceProfilesSnapshot(current, items)
	return projection, true, err
}

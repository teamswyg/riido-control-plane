package riidoaiserver

import "context"

// Read the same committed device credentials as heartbeat authorization.
// Keep this view local to one policy attempt. Owner and coverage must come
// from one commit, without waiting on the writer for unrelated agent state.
func cliPolicyDeviceView(ctx context.Context, owners cliInstallationDeviceOwnerReader) (cliInstallationDeviceOwnerReader, error) {
	store, ok := owners.(*PersistentAIAgentClientStore)
	if !ok {
		return owners, nil
	}
	reader, ok := store.snapshotStore.(deviceHeartbeatSnapshotReader)
	if !ok {
		return owners, nil
	}
	snapshot, found, err := reader.loadDeviceHeartbeatSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errCLIInstallationUnavailable
	}
	view := NewDevelopmentAIAgentClientStore()
	if err := view.restoreSnapshot(snapshot); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return view, nil
}

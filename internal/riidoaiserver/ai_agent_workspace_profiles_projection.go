package riidoaiserver

import "context"

// This is a committed read view, never a full snapshot or a write baseline.
type workspaceProfilesSnapshot struct {
	SchemaVersion        string
	WorkspaceID          string
	Agents               []AgentClientRecord
	TaskThreads          map[string][]AIAgentTaskThreadRecord
	TaskAgentMemberships map[string]map[string]AIAgentTaskMembership
}

type workspaceProfilesSnapshotReader interface {
	loadWorkspaceProfilesSnapshot(context.Context) (workspaceProfilesSnapshot, bool, error)
}

func (s *PersistentAIAgentClientStore) readWorkspaceProfilesProjection(ctx context.Context, principal AuthorizationResult) (AssignedAgentProfileMapResponse, bool, error) {
	view, found, err := s.workspaceProfilesProjectionView(ctx)
	if err != nil || !found {
		return AssignedAgentProfileMapResponse{}, found, err
	}
	view.repairStaleActiveTaskThreads(s.snapshotNow().UTC())
	response, err := view.ListWorkspaceAssignedAgentProfiles(ctx, principal)
	return response, true, err
}

func (s *PersistentAIAgentClientStore) workspaceProfilesProjectionView(ctx context.Context) (*DevelopmentAIAgentClientStore, bool, error) {
	reader, ok := s.snapshotStore.(workspaceProfilesSnapshotReader)
	if !ok {
		return nil, false, nil
	}
	projection, found, err := reader.loadWorkspaceProfilesSnapshot(ctx)
	if err != nil || !found {
		return nil, found, err
	}
	view := NewDevelopmentAIAgentClientStore()
	err = view.restoreSnapshot(AIAgentClientSnapshot{
		SchemaVersion: projection.SchemaVersion, WorkspaceID: projection.WorkspaceID,
		Agents: projection.Agents, TaskThreads: projection.TaskThreads, TaskAgentMemberships: projection.TaskAgentMemberships,
	})
	if err != nil {
		return nil, true, err
	}
	return view, true, nil
}

// A reconciliation that needs to persist changes must recheck the full state
// under the existing write lock and snapshot fence.
func (s *PersistentAIAgentClientStore) reconcileWorkspaceProfiles(ctx context.Context, principal AuthorizationResult, reader AssignmentProjectionReader) (bool, error) {
	view, found, err := s.workspaceProfilesProjectionView(ctx)
	if err != nil {
		return false, err
	}
	if found && !view.repairStaleActiveTaskThreads(s.snapshotNow().UTC()) {
		changed, err := view.ReconcileAIAgentActiveThreadProjections(ctx, principal, "", reader)
		if err != nil || !changed {
			return false, err
		}
	}
	return s.reconcileActiveThreadProjections(ctx, principal, "", reader, found)
}

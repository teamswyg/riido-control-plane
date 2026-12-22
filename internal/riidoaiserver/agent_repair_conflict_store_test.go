package riidoaiserver

import "context"

type repairConflictStore struct {
	committed        AIAgentClientSnapshot
	err              error
	failures, writes int
}

func (s *repairConflictStore) LoadAIAgentClientSnapshot(context.Context) (AIAgentClientSnapshot, bool, error) {
	return s.committed, true, nil
}

func (s *repairConflictStore) SaveAIAgentClientSnapshot(_ context.Context, snap AIAgentClientSnapshot) error {
	s.writes++
	if s.writes <= s.failures {
		return s.err
	}
	s.committed = snap
	return nil
}

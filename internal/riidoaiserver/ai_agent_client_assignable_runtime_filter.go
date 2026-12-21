package riidoaiserver

import (
	"context"
	"errors"
)

// Native reads bind eligibility to the same private view that selected
// visible agents. A missing binding in that view is authoritative.
func (s Server) runtimeBoundAssignableAgents(list AgentClientListResponse) []AgentClientRecord {
	assignable := make([]AgentClientRecord, 0, len(list.Agents))
	for _, agent := range list.Agents {
		if list.runtimeView != nil {
			if _, _, ok := list.runtimeView.LookupAgentRuntimeFact(agent.AgentID); ok {
				assignable = append(assignable, agent)
			}
		} else if _, _, err := s.resolveAgentRuntimeFact(agent.AgentID); err == nil {
			assignable = append(assignable, agent)
		}
	}
	return assignable
}

func (s Server) assignmentRuntime(ctx context.Context, list AgentClientListResponse, id string) (AgentRuntimeBinding, RuntimeRecord, error) {
	if list.runtimeView == nil {
		return s.resolveAgentRuntimeFact(id)
	}
	binding, runtime, ok := list.runtimeView.LookupAgentRuntimeFact(id)
	if !ok {
		return AgentRuntimeBinding{}, RuntimeRecord{}, errors.New("ai agent runtime binding is not configured")
	}
	// The durable assignment store checks its registry again. Refresh a lagging
	// replica only on disagreement, and never route to a different binding.
	if store, ok := s.aiAgent.(*PersistentAIAgentClientStore); ok {
		if current, found := store.LookupAgent(id); !found || current != binding {
			if err := store.refreshAssignmentRegistry(ctx, list.runtimeView); err != nil {
				return AgentRuntimeBinding{}, RuntimeRecord{}, err
			}
		}
	}
	current, local, err := s.resolveAgentRuntimeFact(id)
	if err != nil {
		return AgentRuntimeBinding{}, RuntimeRecord{}, err
	}
	if current != binding || local.RequiresExperimentalOptIn != runtime.RequiresExperimentalOptIn {
		return AgentRuntimeBinding{}, RuntimeRecord{}, errAIAgentSnapshotConflict
	}
	return binding, runtime, nil
}

func (s *PersistentAIAgentClientStore) refreshAssignmentRegistry(ctx context.Context, view *DevelopmentAIAgentClientStore) error {
	if err := s.lockOperationContext(ctx); err != nil {
		return err
	}
	defer s.operationMu.Unlock()
	if err := s.forceReloadMembershipSnapshot(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	view.preserveRuntimeSnapshotLivenessLocked(s.devices, s.daemons, s.deviceCredentials)
	return nil
}

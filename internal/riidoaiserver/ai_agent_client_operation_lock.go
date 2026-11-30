package riidoaiserver

import "context"

// Cancelled reads leave the same queue used by ordinary snapshot operations.
func (s *PersistentAIAgentClientStore) lockOperationContext(ctx context.Context) error {
	return s.operationMu.lockContext(ctx)
}

package riidoaiserver

import (
	"context"
	"errors"
)

type externalSessionWriter interface {
	changeExternalSession(context.Context, AuthorizationResult, AIAgentTaskThreadRecord, externalSessionRequest) (externalSessionLease, error)
}

func (s *Store) changeExternalSession(ctx context.Context, p AuthorizationResult, thread AIAgentTaskThreadRecord, req externalSessionRequest) (externalSessionLease, error) {
	writer, ok := s.operationStore.(externalSessionWriter)
	if !ok {
		return externalSessionLease{}, assignmentDependencyFailure(errors.New("external session store unavailable"))
	}
	return writer.changeExternalSession(ctx, p, thread, req)
}

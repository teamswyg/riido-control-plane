package riidoaiserver

import (
	"context"
	"errors"
)

type runStore interface {
	externalRun(context.Context, AuthorizationResult, AIAgentTaskThreadHistoryRecord, *runRequest) (runView, error)
}

func (s *Store) externalRun(ctx context.Context, p AuthorizationResult, t AIAgentTaskThreadHistoryRecord, q *runRequest) (runView, error) {
	ops, ok := s.operationStore.(runStore)
	if !ok {
		return runView{}, errSessionAuthorityUnavailable
	}
	return ops.externalRun(ctx, p, t, q)
}

func selectedRunThread(history AIAgentTaskThreadHistoryCollectionResponse, task, thread string) (AIAgentTaskThreadHistoryRecord, error) {
	if task == history.TaskID {
		for _, v := range history.Threads {
			if v.TaskID == task && v.ThreadID == thread && cliInstallationID(v.RunID) {
				return v, nil
			}
		}
	}
	return AIAgentTaskThreadHistoryRecord{}, errors.New("run not retained")
}

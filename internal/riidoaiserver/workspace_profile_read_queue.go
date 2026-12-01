package riidoaiserver

import (
	"context"
	"sync"
)

const maxWorkspaceProfileReadGroup = 16

type workspaceProfileRead struct {
	ctx        context.Context
	principal  AuthorizationResult
	reconciler AssignmentProjectionReader
	result     chan workspaceProfileReadResult
}

type workspaceProfileReadResult struct {
	response AssignedAgentProfileMapResponse
	err      error
	retry    bool
}

type workspaceProfileReadGroup struct {
	readers []workspaceProfileRead
}

type workspaceProfileReadQueue struct {
	readGate chan struct{}
	mu       sync.Mutex
	open     *workspaceProfileReadGroup
}

func (q *workspaceProfileReadQueue) join(read workspaceProfileRead) (group *workspaceProfileReadGroup, leader bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.open == nil {
		q.open = &workspaceProfileReadGroup{}
		leader = true
	}
	group = q.open
	group.readers = append(group.readers, read)
	if len(group.readers) == maxWorkspaceProfileReadGroup {
		q.open = nil
	}
	return group, leader
}

func (q *workspaceProfileReadQueue) close(group *workspaceProfileReadGroup) []workspaceProfileRead {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.open == group {
		q.open = nil
	}
	return group.readers
}

func (q *workspaceProfileReadQueue) acquire(ctx context.Context) (func(), error) {
	q.mu.Lock()
	if q.readGate == nil {
		q.readGate = make(chan struct{}, 1)
	}
	gate := q.readGate
	q.mu.Unlock()
	select {
	case gate <- struct{}{}:
		release := func() { <-gate }
		if err := ctx.Err(); err != nil {
			release()
			return nil, err
		}
		return release, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

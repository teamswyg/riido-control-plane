package riidoaiserver

import (
	"context"
	"sync"
)

const maxWorkspaceProfileReadGroup = 16

type workspaceProfileRead struct {
	ctx       context.Context
	principal AuthorizationResult
	result    chan workspaceProfileReadResult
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
	loadMu aiAgentOperationMutex // serialize profile I/O, independently of writers
	mu     sync.Mutex
	open   *workspaceProfileReadGroup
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

package riidoaiserver

import (
	"context"
	"sync"
)

// All snapshot operations share a waiting queue. Polling sync.Mutex.TryLock
// cannot join its handoff queue and can starve while writers keep arriving.
type aiAgentOperationMutex struct {
	once sync.Once
	held chan struct{}
}

func (m *aiAgentOperationMutex) initialize() {
	m.once.Do(func() { m.held = make(chan struct{}, 1) })
}

func (m *aiAgentOperationMutex) Lock() {
	m.initialize()
	m.held <- struct{}{}
}

func (m *aiAgentOperationMutex) Unlock() {
	select {
	case <-m.held:
	default:
		panic("unlock of unlocked AI agent operation mutex")
	}
}

func (m *aiAgentOperationMutex) lockContext(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.initialize()
	select {
	case m.held <- struct{}{}:
		if err := ctx.Err(); err != nil {
			m.Unlock()
			return err
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

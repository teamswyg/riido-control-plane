package riidoaiserver

import (
	"context"
	"sync"
	"time"
)

// All snapshot operations share a waiting queue. Polling sync.Mutex.TryLock
// cannot join its handoff queue and can starve while writers keep arriving.
type aiAgentOperationMutex struct {
	once       sync.Once
	held       chan struct{}
	acquiredAt time.Time
}

func (m *aiAgentOperationMutex) initialize() {
	m.once.Do(func() { m.held = make(chan struct{}, 1) })
}

func (m *aiAgentOperationMutex) Lock() {
	m.initialize()
	m.held <- struct{}{}
	m.acquiredAt = time.Now()
}

func (m *aiAgentOperationMutex) Unlock() {
	heldFor := time.Since(m.acquiredAt)
	select {
	case <-m.held:
		if heldFor >= slowAIAgentOperationHold {
			logSlowAIAgentOperationHold(heldFor)
		}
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
		m.acquiredAt = time.Now()
		if err := ctx.Err(); err != nil {
			m.Unlock()
			return err
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

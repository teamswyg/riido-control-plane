package riidoaiserver

import (
	"context"
	"encoding/json"
)

// One immutable entry per adapter. Only the verified TASK_THREADS payload is
// reusable. Membership, permissions and device state come from each fresh read.
type rosterThreadCache struct {
	gate    aiAgentOperationMutex
	hash    string
	threads map[string][]AIAgentTaskThreadRecord
}

func (c *rosterThreadCache) read(ctx context.Context, hash string, raw []byte) (map[string][]AIAgentTaskThreadRecord, error) {
	if err := c.gate.lockContext(ctx); err != nil {
		return nil, err
	}
	defer c.gate.Unlock()
	if c.hash == hash {
		return c.threads, nil
	}
	var threads map[string][]AIAgentTaskThreadRecord
	if err := json.Unmarshal(raw, &threads); err != nil {
		return nil, err
	}
	for _, rows := range threads {
		for i := range rows {
			compactRosterThread(&rows[i])
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.hash, c.threads = hash, threads
	return threads, nil
}

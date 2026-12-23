package riidoaiserver

import (
	"context"
	"sync"
)

// Cold concurrent readers can share immutable bytes, never the transaction
// that determines which parts, credentials and memberships are current.
type historyBodies struct {
	once   sync.Once
	gate   chan struct{}
	bytes  int
	bodies map[string]string
}

func (s *DynamoDBAIAgentClientSnapshot) readHistoryBodies(ctx context.Context, items []map[string]map[string]string, credentials AWSCredentials, missing []string) ([]map[string]map[string]string, error) {
	if len(missing) == 0 {
		return items, nil
	}
	c := &s.bodies
	c.once.Do(func() { c.gate = make(chan struct{}, 1) })
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	pending := missing[:0]
	for _, hash := range missing {
		if body, ok := c.bodies[hash]; ok {
			items = append(items, historyBodyItem(hash, body))
		} else {
			pending = append(pending, hash)
		}
	}
	start := len(items)
	items, err := s.fetchHistoryBodies(ctx, items, credentials, pending)
	if err != nil {
		return nil, err
	}
	for _, item := range items[start:] {
		body := dynamoDBStringValue(item, "body")
		if c.bodies == nil || c.bytes+len(body) > 32<<20 || len(c.bodies) >= 16384 {
			c.bodies = map[string]string{}
			c.bytes = 0
		}
		c.bodies[dynamoDBStringValue(item, "sk")] = body
		c.bytes += len(body)
	}
	return items, nil
}

func historyBodyItem(hash, body string) map[string]map[string]string {
	return map[string]map[string]string{"pk": {"S": conversationChunkPK}, "sk": {"S": hash}, "body": {"S": body}}
}

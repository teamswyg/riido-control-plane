package riidoaiserver

import "sync"

// The cache is per snapshot store. Only immutable objects whose body hash
// was verified on read or whose PUT succeeded may suppress another PUT.
type taskHistoryCache struct {
	mu       sync.Mutex
	encoded  map[string]string
	stored   map[string]bool
	bytes    int
	rows     map[historyRowKey]historyRow
	rowBytes int
}

func (c *taskHistoryCache) member(raw []byte) (string, error) {
	key := sha256Hex(raw)
	c.mu.Lock()
	body := c.encoded[key]
	c.mu.Unlock()
	if body != "" {
		return body, nil
	}
	body, err := historyMember(raw)
	if err != nil || len(body) > 32<<20 {
		return body, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.encoded == nil || c.bytes+len(body) > 32<<20 || len(c.encoded) >= 16384 {
		c.encoded = map[string]string{}
		c.bytes = 0
	}
	c.encoded[key] = body
	c.bytes += len(body)
	return body, nil
}

func (c *taskHistoryCache) known(hash string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stored[hash]
}

func (c *taskHistoryCache) remember(hash string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stored == nil || len(c.stored) >= 32768 {
		c.stored = map[string]bool{}
	}
	c.stored[hash] = true
}

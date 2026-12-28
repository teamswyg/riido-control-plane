package riidoaiserver

import (
	"encoding/json"
	"reflect"
)

type (
	historyRowKey struct{ part, key string }
	historyRow    struct {
		source any
		raw    []byte
	}
)

// Cache canonical encoding, not permissions or write acceptance. Compare an
// owned copy of every field before reuse: callers may mutate slices, maps and
// pointers in place, including progress display metadata with custom JSON.
func cachedHistoryRow[T any](c *taskHistoryCache, part, key string, value T) ([]byte, error) {
	id := historyRowKey{part, key}
	c.mu.Lock()
	row, found := c.rows[id]
	c.mu.Unlock()
	if found && reflect.DeepEqual(row.source, value) {
		return row.raw, nil
	}
	raw, err := json.Marshal(map[string]T{key: value})
	if err != nil || len(raw) > 32<<20 {
		return raw, err
	}
	owned := cloneHistoryValue(reflect.ValueOf(value)).Interface()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rows == nil || c.rowBytes+len(raw) > 32<<20 || len(c.rows) >= 16384 {
		c.rows = make(map[historyRowKey]historyRow)
		c.rowBytes = 0
	}
	c.rowBytes -= len(c.rows[id].raw)
	c.rows[id] = historyRow{source: owned, raw: raw}
	c.rowBytes += len(raw)
	return raw, nil
}
